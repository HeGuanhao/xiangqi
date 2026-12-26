"""Fit and audit the three-outcome model. Requires only Python and NumPy.

The executable uses the generated coefficients, never PGN files or player IDs.
No games from the final group are used to select a regularizer or a model.
"""
from pathlib import Path
import argparse
import json
import os

for name in ("OPENBLAS_NUM_THREADS", "OMP_NUM_THREADS", "MKL_NUM_THREADS"):
    os.environ[name] = "2"
import numpy as np

# Columns 0..4 are metadata. The Go feature vector starts at column 5.
GAME, YEAR, OUTCOME, PLY, DEPTH = range(5)


def probabilities(x, beta):
    logits = x @ beta.T
    z = np.column_stack((logits[:,0], np.zeros(len(x)), logits[:,1]))
    z = np.exp(z - z.max(axis=1,keepdims=True))
    return z/z.sum(axis=1,keepdims=True)


def fit(rows, width, penalty, half_life):
    """Multinomial logistic regression with draw as the reference outcome."""
    x = np.ascontiguousarray(rows[:,5:5+width])
    y = rows[:,OUTCOME].astype(int)
    w = np.exp2((rows[:,YEAR]-rows[:,YEAR].max())/half_life)
    w /= w.sum()
    labels = np.column_stack((y==0,y==2))
    beta = np.zeros((2,width))
    ridge = np.full_like(beta,penalty)
    ridge[:,0] = 0.
    for _ in range(30):
        p = probabilities(x,beta)[:,[0,2]]
        grad = ((p-labels)*w[:,None]).T @ x + beta*ridge
        if np.abs(grad).max() < 1.e-8:
            return beta
        h = np.diag(ridge.ravel())
        for i in range(2):
            for j in range(i+1):
                q = w*p[:,i]*((i==j)-p[:,j])
                block = x.T @ (x*q[:,None])
                a,b = slice(i*width,(i+1)*width),slice(j*width,(j+1)*width)
                h[a,b] += block
                if i != j:
                    h[b,a] += block.T
        delta = np.linalg.solve(h,grad.ravel()).reshape(beta.shape)
        beta -= delta / max(1,np.abs(delta).max()/3)
    raise RuntimeError("Fit did not converge")


def targets(rows):
    return np.eye(3)[rows[:,OUTCOME].astype(int)]


def loss(p,t):
    return ((p-t)**2).sum(axis=1)


def metrics(p,t):
    return {"brier": float(loss(p,t).mean()),
            "log_loss": float(-np.log((p*t).sum(axis=1)).mean())}


def bootstrap(rows, fixed, full, t):
    """Paired game bootstrap, so nearby positions are never independent trials."""
    return paired_interval(rows,loss(fixed,t),loss(full,t))


def paired_interval(rows, baseline_error, model_error):
    _,idx = np.unique(rows[:,GAME],return_inverse=True)
    base, model = [np.bincount(idx, weights=errors) for errors in (baseline_error,model_error)]
    rng = np.random.default_rng(4217)
    values = []
    for _ in range(2000):
        sample = rng.integers(0,len(base),size=len(base))
        values.append(1-model[sample].sum()/base[sample].sum())
    return np.quantile(values,[.025,.975]).tolist()


def reliability(p,t,columns):
    estimate = p[:,columns].ravel()
    outcome = t[:,columns].ravel()
    bands = []
    for step in range(10):
        mask = (estimate >= step/10) & (estimate < (step+1)/10)
        if mask.any():
            bands.append(dict(start=step*10, count=int(mask.sum()),
                              predicted=float(estimate[mask].mean()), actual=float(outcome[mask].mean())))
    return bands


def size(rows):
    _,first = np.unique(rows[:,GAME],return_index=True)
    return dict(games=len(first),positions=len(rows),results=targets(rows[first]).sum(axis=0).astype(int).tolist())


def intervals(rows):
    ply = rows[:,PLY]
    return [("all",ply>0),("1-20",ply<=20),("21-60",(ply>20)&(ply<=60)),("61+",ply>60)]


def verify_deployment(directory, rows, beta):
    """Check the predictions of Go Position.Chances on each held-out position."""
    held_out = rows[rows[:,YEAR]>=2009]
    got = np.loadtxt(directory/"deployed.csv",delimiter=",",skiprows=1)
    if got.shape != (len(held_out),7) or not np.array_equal(got[:,:4],held_out[:,:4]):
        raise ValueError("Replay does not match evaluation positions")
    raw = probabilities(held_out[:,5:],beta)*10000
    units = np.floor(raw)
    # Stable sort breaks equal remainders in the same order as the game.
    order = np.argsort(-(raw-units), axis=1, kind="stable")
    remaining = 10000-units.sum(axis=1)
    for i in range(3):
        rows_to_round = np.flatnonzero(remaining > i)
        units[rows_to_round,order[rows_to_round,i]] += 1
    mismatched = (units!=got[:,4:]).any(axis=1).sum()
    difference = np.abs(raw-got[:,4:]).max()
    print("Replay parity",directory,len(got),"positions,",mismatched,
          "different after rounding, largest error in basis points",difference)
    if difference > 1 or np.any(got[:,4:].sum(axis=1)!=10000):
        raise ValueError("Deployment differs from the fitted model")


def audit(rows, beta):
    """Use the frozen model. Score the 3-way prediction and the trend separately.

    The constant comparator here gets to see the entire evaluation set's
    outcomes. It is an optimistic lower bound for any constant forecast.
    """
    if rows.shape[1] != 5 + beta.shape[1] or (rows[:,YEAR] < 2009).any():
        raise ValueError("Expected held-out data only")
    p = probabilities(rows[:,5:], beta)
    y = targets(rows)
    # Expected Red points include half the draws. In contrast, a win counts
    # only wins. Never score an expected point as a predicted outright win.
    points = np.array([1., .5, 0.])
    expected, actual = p @ points, y @ points
    results = {}
    for key, mask in intervals(rows):
        q,t = p[mask],y[mask]
        fixed = np.broadcast_to(t.mean(axis=0),t.shape)
        pred,score = expected[mask],actual[mask]
        error = (pred-score)**2
        baseline = (score.mean()-score)**2
        results[key] = dict(**size(rows[mask]),
            predicted=q.mean(axis=0).tolist(),actual=t.mean(axis=0).tolist(),
            constant=metrics(fixed,t),model=metrics(q,t),
            score_mse=float(error.mean()),constant_mse=float(baseline.mean()),
            winning_bands=reliability(q,t,[0,2]),
            score_gain_95=paired_interval(rows[mask],baseline,error),
            score_bands=reliability(np.stack([pred,1-pred],axis=1),
                                    np.stack([score,1-score],axis=1),[0,1]))
        print("Audit",key,"WDL Brier",round(results[key]["model"]["brier"],5),
              "vs",round(results[key]["constant"]["brier"],5),
              "score MSE",round(error.mean(),5),"vs",round(baseline.mean(),5))
    return results


def train(rows):
    train = rows[rows[:,YEAR] < 2006]
    dev = rows[(rows[:,YEAR]>=2006)&(rows[:,YEAR]<2009)]
    test = rows[rows[:,YEAR]>=2009]
    for group in (train,dev,test):
        if size(group)["games"] < 200:
            raise ValueError("Insufficient sample in a time group")
    width = rows.shape[1]-5
    options = {}
    # Choose by validation Brier loss only. Both trainable alternatives get
    # the same selection procedure. The constant baseline uses the historical
    # outcome frequencies of the sampled positions.
    for count in (3,width):
        trials = []
        for half_life in (12,1000000):
            for penalty in (0.0001,0.001,0.01):
                b = fit(train,count,penalty,half_life)
                score = loss(probabilities(dev[:,5:5+count],b),targets(dev)).mean()
                trials.append((score,penalty,half_life))
        options[count] = min(trials)
        print("Validation",count,options[count],flush=True)
    before = rows[rows[:,YEAR]<2009]
    models = {c:fit(before,c,*v[1:]) for c,v in options.items()}
    y = targets(test)
    fixed = np.broadcast_to(targets(before).mean(axis=0),y.shape)
    material,full = [probabilities(test[:,5:5+c],models[c]) for c in (3,width)]
    report = dict(train=size(train),validation=size(dev),test=size(test),
                  validation_choice=options,opening_prior=size(before)["results"],
                  metrics={},
                  draw_bands=reliability(full,y,[1]),
                  gain_95=bootstrap(test,fixed,full,y))
    for key,select in intervals(test):
        stats = {k:metrics(p[select],y[select]) for k,p in
                 (("fixed",fixed),("material",material),("full",full))}
        stats.update(size(test[select]))
        report["metrics"][key]=stats
        print(key,stats,flush=True)
    report["material_gain_95"] = bootstrap(test,material,full,y)
    report["audit"] = audit(test,models[width])
    report["winning_bands"] = report["audit"]["all"]["winning_bands"]
    return models[width],report


def write_go(path,beta,r):
    def vector(values):
        return ', '.join(f"{v:.12g}" for v in values)
    games = sum(r["opening_prior"])
    output = f"""// Code generated by tools/odds/fit.py from CCPD match records. DO NOT EDIT.
// Yu-Han Tseng (CC BY 4.0), source and transformations in docs/odds.md.
package chess

// Opening frequencies, then fitted log-odds of Red and Black versus a draw.
var initialCounts = [3]int{{{vector(r["opening_prior"])}}}

var weights = [2][{beta.shape[1]}]float64{{
    {{{vector(beta[0])}}},
    {{{vector(beta[1])}}},
}}
"""
    path.write_text(output,encoding="utf8",newline="\n")
    print("Fitted games",games)


def write_bands(path, report):
    """Publish only aggregate hold-out counts for the in-game explanation."""
    bands = report["winning_bands"]
    if [b["start"] for b in bands] != list(range(0,100,10)):
        raise ValueError("Missing win probability bin")
    counts = [[b["count"],round(b["count"]*b["actual"])] for b in bands]
    if sum(a for a,_ in counts) != 2*report["test"]["positions"]:
        raise ValueError("Incomplete calibration table")
    output = f"""// Generated by tools/odds/fit.py from CCPD (Yu-Han Tseng, CC BY 4.0).
// Audit only. Never adjust the model on the held-out outcomes.
export const fittedGames = {sum(report["opening_prior"])}
export const heldOutGames = {report["test"]["games"]}
export const openingTest = {report["test"]["results"]}
// [number of side forecasts, observed wins] per 10% band, Red and Black pooled.
export const winBands = {json.dumps(counts)}
"""
    path.write_text(output,encoding="utf8",newline="\n")


def write_html(path, master, blitz):
    """Make an offline comparison using aggregates only, outside the game."""
    data = {}
    for name, corpus in (("master",master),("blitz",blitz)):
        data[name] = {}
        for stage, audit_row in corpus.items():
            data[name][stage] = {
                "games": audit_row["games"], "positions": audit_row["positions"],
                "bands": audit_row["winning_bands"],
                "draw": [audit_row["predicted"][1],audit_row["actual"][1]],
                "gain": 1-audit_row["score_mse"]/audit_row["constant_mse"],
            }
    template = Path(__file__).with_name("report.html").read_text(encoding="utf8")
    page = template.replace("__AUDIT_DATA__",json.dumps(data,allow_nan=False))
    path.write_text(page,encoding="utf8",newline="\n")


if __name__=="__main__":
    args = argparse.ArgumentParser()
    args.add_argument("folder",type=Path)
    args.add_argument("--go",type=Path,help="optional path to the generated coefficients")
    args.add_argument("--bands",type=Path,help="optional path for the in-game reliability table")
    args.add_argument("--blitz",type=Path,help="separate directory for an optional external audit")
    args.add_argument("--verify",action="store_true",help="compare with the game's deployed.csv files")
    args.add_argument("--html",type=Path,help="offline report, requires the independent --blitz audit")
    config = args.parse_args()
    if config.html and not config.blitz:
        args.error("--html requires --blitz")
    data = np.loadtxt(config.folder/"features.csv",delimiter=",",skiprows=1)
    if data.shape[1]!=35 or not np.isfinite(data).all():
        raise ValueError("Invalid feature matrix")
    model,report = train(data)
    if config.verify:
        verify_deployment(config.folder,data,model)
    (config.folder/"report.json").write_text(json.dumps(report,indent=2)+"\n",encoding="utf8")
    if config.go:
        write_go(config.go,model,report)
    if config.bands:
        write_bands(config.bands,report)
    if config.blitz:
        if config.blitz.resolve() == config.folder.resolve():
            raise ValueError("Use a separate folder for the external audit")
        other = np.loadtxt(config.blitz/"features.csv",delimiter=",",skiprows=1)
        if config.verify:
            verify_deployment(config.blitz,other,model)
        external = audit(other,model)
        (config.blitz/"report.json").write_text(json.dumps(external,indent=2)+"\n",encoding="utf8")
        if config.html:
            write_html(config.html,report["audit"],external)
