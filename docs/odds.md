# AI 胜率，哪些数字值得看

**优先看第 20 手以后的走势。** 联机时的绿色曲线表示红方预期得分，0.50 表示均势。人机局分别画出红胜、和棋、黑胜三条概率曲线，红方预期得分单独显示在上方。三项概率描述相近的大师局面。快棋、让子、水平悬殊或对低档电脑时，实际胜负可能差很多。

![人机回看，红胜、和棋和黑胜分别画线](ai-review.png)

解压 Windows 版 ZIP 后，可以双击 [odds-report.html](odds-report.html) 打开离线实测图。选择「网络快棋」和「第 61 手起」，再点 70% 到 80% 区间，看看它和整盘统计的差别。

![局域网双人对局第 44 手的走势与胜率](odds.png)

上图里红胜 78%，红方预期得分 0.83。两项的差别来自和棋。红胜得 1 分，和棋得半分，黑胜得 0 分。程序按取整前的概率计算，所以直接用界面上的整数百分比反推有时会差 0.01 分。

点击曲线能查看当时的棋盘和估计。「最大变化」定位相邻两手之间预期得分差的绝对值最大处。再点「对比前一手」可以来回切换。它可能来自战术机会、强制交换，也可能是短搜索的误差。只看这一点无法断定哪步是错着。

## 数字从哪里来

1. 开局按 19,386 局大师赛果统计，红胜 7,931 局、和棋 6,140 局、黑胜 5,315 局。落子之后才开始评估局面。
2. 每手由房主的 Go 引擎分析走完这一步的棋盘。搜索逐层加深至 3 层，继续分析短期吃子和应将，每次最多搜索 8,400 个节点。达到上限只采用已经完成的层。模型同时参考子力差、剩余进攻子力、士象防守、局面分、走棋方、将军状态、手数和搜索稳定性，共 30 项输入（含常数项）。
3. 以和棋为参照，使用有正则化的多项逻辑回归，从实战最终赛果拟合红胜与黑胜两组参数。三种结果各有概率，合计 100%。既没有给先手预设一个任意优势，也没有用随机数制造波动。
4. 每手的估计只计算一次。联机两边、重连和翻转棋盘共用结果。悔棋会截断被撤回的部分。实战结果单独展示，将死那一步不补 100%，认输或议和不会改写之前的预测。

分析只依靠内置模型，离线也能使用。局域网访客会收到对局和估计，房主不会把棋局发给第三方分析服务。模型没有双方身份、等级、用时和人机难度，也无法据此推断个人胜率。

## 大师棋谱的留出测试

原始数据取自 Yu-Han Tseng 的 [Chinese Chess Practical Dataset（CCPD）](https://github.com/Yvonne761/Chinese-Chess-Practical-Dataset/tree/368a47a947773dd8692c026e286dd19b6277b993)，按其[仓库许可](https://github.com/Yvonne761/Chinese-Chess-Practical-Dataset/blob/368a47a947773dd8692c026e286dd19b6277b993/LICENSE)标注为 [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)。这里只用「大師對局」目录。处理包括转码、走法标准化、过滤、去重、棋盘回放、重新评分和参数拟合。程序随附拟合后的系数和汇总统计，原始棋谱不随程序分发。

从 53,685 份记录中剔除结果不明的 34 份、没有可用年份的 6,048 份和不足 24 手的 194 份。再排除 4,084 份不能合法回放或终局不符的记录、20,115 份重复记录（含左右镜像）、105 组结果冲突的记录，以及 1,293 份与较晚分组前 24 手完全相同的棋谱。最后保留 21,812 局。年份取赛事名和日期标签里可识别的较晚年份，存在原始标签标错的可能。

| 用途 | 年份标签 | 整局数 | 抽样局面数 |
|---|---:|---:|---:|
| 训练候选模型 | 2005 年及以前 | 15,739 | 130,163 |
| 选择正则强度与时间权重 | 2006 至 2008 年 | 3,647 | 29,560 |
| 最终留出测试 | 2009 年及以后 | 2,426 | 18,823 |

一手指一方落子一次。每十手按变化的偏移量抽取一个局面，排除开局和棋谱最后一手。一个局面只能使用该时刻已知的信息。按整局分组，先在验证组选择参数，用前两组合并重新拟合，最后一组只用于检验和展示。短于 24 手的速败局、非标准起局、未记录的棋手水平以及和棋规则差异都会影响适用范围。

### 比固定比例和只看子力好多少

三分类 Brier 分数是将红胜、和棋、黑胜预测分别与实际结果（对应项为 1，其余为 0）相减，平方后求和，再对测试局面取平均。**越低越好。** 固定比例取自拟合组的抽样局面，子力模型只使用常数、变换后的子力差和差的绝对值。两种可训练模型走同样的验证流程。

| 手数 | 局面数 | 固定比例 | 只看子力 | 实际模型 |
|---|---:|---:|---:|---:|
| 全部 | 18,823 | 0.6597 | 0.6245 | 0.5735 |
| 1-20 | 4,852 | 0.6609 | 0.6667 | 0.6643 |
| 21-60 | 8,633 | 0.6602 | 0.6383 | 0.5728 |
| 61+ | 5,338 | 0.6578 | 0.5637 | 0.4920 |

整体误差相对固定比例降低 **13.1%**，相对只看子力降低 **8.2%**。按整局配对重抽样 2,000 次，改善幅度的 95% 区间分别为 11.7%～14.4% 和 7.2%～9.2%。三者对数损失分别为 1.0882、1.0366、0.9558。前 20 手模型略逊于固定比例，所以界面提示「参考较弱」。这些改善幅度衡量概率误差，不能解释成猜中胜负的比例。

### 估计七成多时，结果如何

![点问号查看当前概率档的实际表现](odds-sample.png)

每个测试局面有红、黑两次单方获胜预测。按取整前概率每 10 个百分点分档，左端含、右端不含。面板展示两方中胜率较高一方所处档位。样本单位是单方预测次数，多次可能来自同一盘。同档频率用于核对模型，不能直接当作这盘棋的答案。

| 估计区间 | 预测次数 | 平均估计 | 实际赢棋比例 |
|---|---:|---:|---:|
| 0%～10% | 4,711 | 4.6% | 5.9% |
| 10%～20% | 4,373 | 15.2% | 16.4% |
| 20%～30% | 8,687 | 25.4% | 26.1% |
| 30%～40% | 7,160 | 35.4% | 34.6% |
| 40%～50% | 5,402 | 44.2% | 40.3% |
| 50%～60% | 2,507 | 54.6% | 51.4% |
| 60%～70% | 1,833 | 64.7% | 59.4% |
| 70%～80% | 1,417 | 74.8% | 72.7% |
| 80%～90% | 1,181 | 84.8% | 83.8% |
| 90%～100% | 375 | 92.8% | 93.1% |

70%～80% 这一档平均估计 74.8%，1,417 次里有 1,030 次赢棋，实际为 72.7%。60%～70% 这一档偏乐观约 5.3 个百分点。单看整体平均值会漏掉这种偏差。

## 换成网络快棋会怎样

用 boyofans 发布的 [Online Chinese Chess (Xiangqi) v2](https://www.kaggle.com/datasets/boyofans/onlinexiangqi) 做一次独立的非商业本地检验。该数据来自 PlayOK 网络快棋，标注为 [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/)。只用走法与结果做复测，不将这份数据用于训练、选参数或随程序分发。

原始 10,000 局里有 215 局和棋。排除缺少走法的 100 局、过短的 498 局，以及 249 局无法复现或结果不符的棋谱后，保留 **9,153 局、62,409 个局面**。与大师数据按整局及左右镜像核对，未发现完全相同的记录。这里不要求开局与大师样本不同。

- **三项概率不能照搬。** 保留的 9,153 局中有 144 局和棋（1.57%）。按抽样局面计，模型平均估计和棋 22.78%，实际仅 2.84%。长棋局会贡献更多局面，所以按局面统计和按整局统计的比例不同。
- **走势仍然有参考价值。** 以红胜 1 分、和棋半分、黑胜 0 分计算实际得分，比较预期得分和实际得分的均方误差。整体相对常数降低 14.9%，按整局重抽样的 95% 区间为 13.5%～16.2%。第 21～60 手下降 18.9%，第 61 手起下降 26.1%。两方一起分档时，估计得分在 0.70～0.80 的一方，在这批快棋平均实际得分约 0.67，可见优势幅度也常被高估。

这张表给常数对照一个额外便利，直接取该行测试局面的实际比例或实际平均得分，是在这批样本上表现最好的固定值。两组指标都越低越好。三项概率与预期得分使用不同量纲，分别横向比较。

| 手数 | 局面数 | 常数 Brier | 模型 Brier | 常数得分均方误差 | 模型得分均方误差 |
|---|---:|---:|---:|---:|---:|
| 全部 | 62,409 | 0.5262 | 0.5376 | 0.2424 | 0.2064 |
| 1-20 | 18,306 | 0.5140 | 0.6470 | 0.2454 | 0.2456 |
| 21-60 | 29,905 | 0.5170 | 0.4962 | 0.2449 | 0.1985 |
| 61+ | 14,198 | 0.5586 | 0.4836 | 0.2334 | 0.1724 |

快棋里，单方胜率估在 70%～80% 的 5,823 次预测中有 4,245 次赢棋，实胜 72.9%。如果只看第 61 手及以后，同一档的 1,698 次预测里有 1,142 次赢棋，实胜 67.3%。某个区间整体接近估计，换一个阶段仍会有偏差。

同一盘的多个局面相关，重抽样时保留整盘。区间描述在这批游戏上按局抽样的不确定性，未涵盖平台差异、同一选手反复出现、年代变化或快棋超时。没有单独验证本项目三个电脑难度的获胜概率。

## 参考过哪些产品和源码

| 参考 | 值得借鉴的设计 | 在本项目里的取舍 |
|---|---|---|
| [天天象棋](https://apps.apple.com/cn/app/%E5%A4%A9%E5%A4%A9%E8%B1%A1%E6%A3%8B/id403941510) | 局势分析、智能复盘、残局训练 | 对局中只留小面板。下一步可以让玩家收藏关键局面，局后重练 |
| [Xiangqi.com 分析棋盘](https://www.xiangqi.com/help/analysis)与[变例](https://www.xiangqi.com/help/annotation) | 走势、逐步回看、研究其他走法 | 先实现一步定位变化和前后对照。局后从这步另开一盘最值得接着做 |
| [中国象棋云库](https://chessdb.cn/cloudbook_api.html) | 区分局面评分和胜、和、负统计 | 清楚区分模型估计与实测比例，保留离线能力 |
| [皮卡鱼源码](https://github.com/official-pikafish/Pikafish/blob/master/src/uci.cpp#L482-L539)与[运行说明](https://www.pikafish.com/wiki/en/reference/engine-runtime.html) | 按剩余子力和引擎估值建模，分别计算胜、和、负 | 使用当前引擎的局面分和阶段特征，在自己的评分尺度上重新拟合 |
| [Stockfish WDL_model](https://github.com/official-stockfish/WDL_model/blob/master/scoreWDL.py)和[Lichess 的换算实现](https://github.com/lichess-org/scalachess/blob/master/core/src/main/scala/eval.scala) | 用样本检验分数与结果的关系，区分得分曲线和获胜概率 | 参考统计方法，国际象棋参数没有用于中国象棋 |

商业产品只参考公开功能说明。上面列出的开源项目用于阅读设计，程序没有打包这些引擎、源码、网络权重或现成的换算系数。

## 从源代码复现

日常玩棋无需安装 Python 或下载棋谱。以下是给开发者的复测步骤，在项目根目录用 PowerShell 执行。此次使用 Go 1.26.8、Python 3.12.16、NumPy 2.3.5。工具脚本需要 Python 3.10 以上及 NumPy。

1. 下载 [CCPD 固定版本](https://codeload.github.com/Yvonne761/Chinese-Chess-Practical-Dataset/zip/368a47a947773dd8692c026e286dd19b6277b993)，原样保存为 `output/chances/matches.zip`。本次文件 SHA-256 为 `f296f320aee4cc1cf1bf7f580dd5c3037e4b6aa261e736c9182d5ceb5a839fa2`。
2. 在不会提交到 Git 的 `output` 目录生成标准走法和特征矩阵。下面把复核用系数写到输出目录，避免改动项目正在使用的文件。

```powershell
New-Item -ItemType Directory -Force output/chances | Out-Null
python tools/odds/prepare.py output/chances/matches.zip output/chances/games.txt
$env:XIANGQI_CORPUS = (Resolve-Path output/chances).Path
$env:XIANGQI_EXCLUDE = $null
$env:XIANGQI_VERIFY = $null
go test -tags calibration -count=1 -timeout 75m -run '^TestCorpus$' -v ./internal/chess
$env:XIANGQI_VERIFY = '1'
go test -tags calibration -count=1 -timeout 75m -run '^TestCorpus$' -v ./internal/chess
python tools/odds/fit.py output/chances --verify --go output/chances/_repeat.go --bands output/chances/repeat-audit.js
gofmt -w output/chances/_repeat.go
```

`report.json` 列出分组规模、参数选择、分档、误差和区间。可对比 `_repeat.go` 和 `internal/chess/coefficients.go`，以及 `repeat-audit.js` 和 `web/odds-audit.js`。程序用最大余数法把三项概率取整到万分位，`--verify` 对比每个测试局面的游戏输出与训练端输出。平台或线性代数库不同可能导致系数末位差异。

3. 可选的快棋复验需要另行从上方 Kaggle 页面取得第 2 版压缩包，保存为 `output/chances/online.zip`。本次文件 SHA-256 为 `322ed68bdec0e5aaee61987c6e4eadf4ad6d264b3ecbfa7e18b5a8e0e4275a89`。两个数据集使用各自的目录。

```powershell
New-Item -ItemType Directory -Force output/chances/blitz | Out-Null
python tools/odds/prepare_blitz.py output/chances/online.zip output/chances/blitz/games.txt
$env:XIANGQI_CORPUS = (Resolve-Path output/chances/blitz).Path
$env:XIANGQI_EXCLUDE = (Resolve-Path output/chances/games.txt).Path
$env:XIANGQI_VERIFY = $null
go test -tags calibration -count=1 -timeout 75m -run '^TestCorpus$' -v ./internal/chess
$env:XIANGQI_VERIFY = '1'
go test -tags calibration -count=1 -timeout 75m -run '^TestCorpus$' -v ./internal/chess
python tools/odds/fit.py output/chances --blitz output/chances/blitz --verify --html output/chances/胜率实测.html
$env:XIANGQI_CORPUS = $null
$env:XIANGQI_EXCLUDE = $null
$env:XIANGQI_VERIFY = $null
```

快棋统计在 `output/chances/blitz/report.json`。双击 `胜率实测.html` 可以离线切换数据集、手数和胜率区间。发行包中的 `docs/odds-report.html` 使用同一份输出。本次分别对 18,823 和 62,409 个留出局面重新调用游戏的 `Position.Chances`。与训练脚本按同样规则取整后逐项对比，81,232 个局面全部一致。这项检查验证两端计算是否相同，预测能力请看上面的两组实测。
