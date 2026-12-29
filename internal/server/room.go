package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"xiangqi/internal/chess"
)

type command struct {
	Action   string      `json:"action"`
	Room     string      `json:"room"`
	Previous string      `json:"previous"`
	Version  uint64      `json:"version"`
	Seen     uint64      `json:"seen"`
	Mode     string      `json:"mode"`
	Side     string      `json:"side"`
	Level    string      `json:"level"`
	Move     *chess.Move `json:"move"`
	Ply      *int        `json:"ply,omitempty"`
}

type proposal struct {
	Kind  string `json:"kind"`
	By    string `json:"by"`
	Count int    `json:"count,omitempty"`
}

type toss struct {
	ID   uint64 `json:"id"`
	From int    `json:"from"`
	To   int    `json:"to"`
	at   time.Time
}

const tomatoDelay = 2500 * time.Millisecond

type snapshot struct {
	Room           string          `json:"room"`
	Mode           string          `json:"mode"`
	Level          string          `json:"level"`
	BotDepth       int             `json:"botDepth,omitempty"`
	Version        uint64          `json:"version"`
	Side           string          `json:"side"`
	Ready          bool            `json:"ready"`
	Closed         bool            `json:"closed"`
	Away           bool            `json:"away"`
	OpponentAway   bool            `json:"opponentAway"`
	Turn           string          `json:"turn"`
	Board          string          `json:"board"`
	Check          bool            `json:"check"`
	Legal          []chess.Move    `json:"legal"`
	History        []chess.Record  `json:"history"`
	Result         string          `json:"result"`
	Winner         string          `json:"winner"`
	Request        *proposal       `json:"request"`
	Undo           int             `json:"undo"`
	Event          string          `json:"event"`
	Sequence       uint64          `json:"sequence"`
	Tomatoes       []toss          `json:"tomatoes,omitempty"`
	TomatoWaitMS   int64           `json:"tomatoWaitMs,omitempty"`
	Chances        []chess.Chances `json:"chances"`
	Advice         *chess.Advice   `json:"advice,omitempty"`
	pendingChances []func() chess.Chances
}

type problem struct {
	Status  int    `json:"-"`
	Message string `json:"error"`
}

func invalid(msg string) *problem { return &problem{http.StatusBadRequest, msg} }

type room struct {
	code, mode, level string
	owner, guest      string
	first             chess.Side // colour chosen by the owner
	game              *chess.Game
	version           uint64
	request           *proposal
	event             string
	closed            bool
	changed           chan struct{}
	active            time.Time
	cancel            context.CancelFunc
	sequence          uint64
	throws            [2]toss
	away              [2]bool
	forecasts         []func() chess.Chances
	coach             func() chess.Advice
	botDepth          int
}

func seatIndex(side chess.Side) int {
	if side == chess.Black {
		return 1
	}
	return 0
}

func (r *room) side(player string) chess.Side {
	if player == "" {
		return 0
	}
	if player == r.owner {
		return r.first
	}
	if player == r.guest {
		return -r.first
	}
	return 0
}

func (r *room) ready() bool { return r.mode == "ai" || r.guest != "" }

func (r *room) undoCount(side chess.Side) int {
	n := 1
	if r.game.Position.Turn == side {
		n = 2
	}
	if n > len(r.game.Moves) || r.closed || (r.game.Result != "" && r.mode == "lan") {
		return 0
	}
	return n
}

// The computer may reply between a click on Undo and the request arriving.
// Only accept the immediately following bot reply if the client named the
// same pre-move position. A second undo or any other change still conflicts.
func (r *room) sameDecision(c command) bool {
	return r.mode == "ai" && c.Action == "undo" && c.Ply != nil &&
		c.Version == r.version-1 && r.event == "move" && r.game.Position.Turn == r.first &&
		len(r.game.Moves) >= 2 && *c.Ply == len(r.game.Moves)-2
}

// Only public game data crosses the wire. In particular, knowing a room
// number never grants control of a seat that someone has already taken.
func (r *room) view(side chess.Side) *snapshot {
	g := r.game
	v := &snapshot{
		Room: r.code, Mode: r.mode, Level: r.level, Version: r.version,
		Side: side.String(), Ready: r.ready(), Closed: r.closed, BotDepth: r.botDepth,
		Away: r.away[seatIndex(side)], OpponentAway: r.away[seatIndex(-side)],
		Turn: g.Position.Turn.String(), Board: g.Position.String(), Check: g.Check,
		History: slices.Clone(g.Moves), Result: g.Result, Winner: g.Winner.String(),
		Request: r.request, Undo: r.undoCount(side), Event: r.event,
		Sequence:       r.sequence,
		pendingChances: slices.Clone(r.forecasts),
	}
	// Send a duration for this seat only. A refreshed tab does not share
	// the server's clock and should not re-enable a reaction prematurely.
	if left := tomatoDelay - time.Since(r.throws[seatIndex(side)].at); left > 0 {
		v.TomatoWaitMS = (left + time.Millisecond - 1).Milliseconds()
	}
	for _, t := range r.throws {
		if t.ID > 0 && time.Since(t.at) < 2*time.Second {
			v.Tomatoes = append(v.Tomatoes, t)
		}
	}
	if v.Ready && !r.closed && g.Position.Turn == side && r.request == nil {
		v.Legal = slices.Clone(g.Legal)
	}
	return v
}

// All room transitions are serialized. No HTTP writes, long polls or
// computer searches are performed with this mutex held.
type hub struct {
	mu      sync.Mutex
	rooms   map[string]*room
	workers chan struct{}
}

func newHub() *hub {
	return &hub{rooms: make(map[string]*room), workers: make(chan struct{}, max(1, min(4, runtime.GOMAXPROCS(0)/2)))}
}

func (h *hub) remove(r *room) {
	delete(h.rooms, r.code)
	if r.cancel != nil {
		r.cancel()
	}
	close(r.changed)
}

func (h *hub) close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, r := range h.rooms {
		h.remove(r)
	}
}

func (h *hub) prune() {
	for _, r := range h.rooms {
		if time.Since(r.active) > 12*time.Hour {
			h.remove(r)
		}
	}
}

func (h *hub) detach(code, player string) {
	r := h.rooms[code]
	if r == nil || r.side(player) == 0 {
		return
	}
	if r.mode == "ai" || !r.ready() || r.closed {
		h.remove(r)
		return
	}
	r.closed = true
	r.request = nil
	if r.game.Result == "" {
		r.game.Finish(-r.side(player), "left")
	}
	h.publish(r, "left")
}

func (h *hub) create(c command, player string) (*room, *problem) {
	if c.Mode != "ai" && c.Mode != "lan" {
		return nil, invalid("请选择对战方式")
	}
	if c.Side != "red" && c.Side != "black" {
		return nil, invalid("请选择先后手")
	}
	if c.Mode == "ai" && !chess.ValidLevel(c.Level) {
		return nil, invalid("请选择低、中或高")
	}
	h.prune()
	if len(h.rooms) >= 512 {
		return nil, &problem{http.StatusServiceUnavailable, "房间暂时已满，请稍后再试"}
	}
	var code string
	for {
		if c.Mode == "lan" {
			n, err := rand.Int(rand.Reader, big.NewInt(900000))
			if err != nil {
				return nil, invalid("创建失败，请重试")
			}
			code = fmt.Sprintf("%06d", 100000+n.Int64())
		} else {
			var buf [12]byte
			if _, err := rand.Read(buf[:]); err != nil {
				return nil, invalid("创建失败，请重试")
			}
			code = hex.EncodeToString(buf[:])
		}
		if h.rooms[code] == nil {
			break
		}
	}
	r := &room{code: code, owner: player, first: chess.Red, mode: c.Mode, game: chess.New()}
	if c.Side == "black" {
		r.first = chess.Black
	}
	if c.Mode == "ai" {
		r.level = c.Level
	}
	h.detach(c.Previous, player)
	h.rooms[code] = r
	h.publish(r, "create")
	return r, nil
}

func (r *room) notify() {
	if r.changed != nil {
		close(r.changed)
	}
	r.changed = make(chan struct{})
}

// Presence and reactions share a notification sequence separate from the
// board version. They must not invalidate a move being made at the same time.
func (r *room) setAway(side chess.Side, away bool) *problem {
	if r.mode != "lan" || !r.ready() || r.closed || r.game.Result != "" {
		return invalid("只能在进行中的双人对局里设置暂离")
	}
	i := seatIndex(side)
	if r.away[i] != away {
		r.away[i] = away
		r.sequence++
		r.notify()
	}
	return nil
}

func (r *room) tomato(side chess.Side) *problem {
	if !r.ready() || r.closed {
		return invalid("对方尚未加入或已离开")
	}
	idx := seatIndex(side)
	own, other := byte('K'), byte('k')
	if side == chess.Black {
		own, other = other, own
	}
	now := time.Now()
	if now.Sub(r.throws[idx].at) < tomatoDelay {
		return &problem{http.StatusTooManyRequests, "稍等一下再丢"}
	}
	board := r.game.Position.String()
	from, to := strings.IndexByte(board, own), strings.IndexByte(board, other)
	i := len(r.game.Moves) - 1
	if r.game.Position.Turn != side {
		i--
	}
	if i >= 0 {
		m := r.game.Moves[i]
		if board[m.To] == m.Piece[0] {
			to = m.To
		}
	}
	r.sequence++
	r.throws[idx] = toss{ID: r.sequence, From: from, To: to, at: now}
	r.notify()
	return nil
}

func (h *hub) publish(r *room, event string) {
	r.coach = nil
	if event != "move" || r.game.Position.Turn != r.first {
		r.botDepth = 0
	}
	r.trackPosition()
	if r.game.Result != "" || r.closed {
		r.away = [2]bool{}
	}
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
	r.notify()
	r.version++
	r.active = time.Now()
	r.event = event
	if r.mode != "ai" || r.game.Result != "" || r.game.Position.Turn == r.first {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	go h.think(ctx, r, r.version, r.game.Analysis(), r.level)
}

func (h *hub) think(ctx context.Context, r *room, version uint64, a chess.Analysis, level string) {
	// Keep immediate replies readable without tying up a CPU slot.
	delay := time.NewTimer(340 * time.Millisecond)
	defer delay.Stop()
	select {
	case <-ctx.Done():
		return
	case h.workers <- struct{}{}:
	}
	m, depth := a.ChooseWithDepth(ctx, level)
	<-h.workers
	select {
	case <-ctx.Done():
		return
	case <-delay.C:
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if ctx.Err() == nil && h.rooms[r.code] == r && r.version == version && r.game.Play(m) {
		r.botDepth = depth
		h.publish(r, "move")
	}
}

func (r *room) act(c command, side chess.Side) *problem {
	if r.closed {
		return invalid("对方已离开，请新建房间")
	}
	if !r.ready() {
		return invalid("正在等待对方加入")
	}
	g := r.game
	// A practice rewind must never enter the LAN proposal/accept path.
	// Only positions where the human is to move can be resumed.
	if c.Action == "rewind" {
		if r.mode != "ai" || c.Ply == nil {
			return invalid("只能在人机对局中从指定位置重下")
		}
		ply := *c.Ply
		if ply < 0 || ply >= len(g.Moves) || (ply%2 == 0) != (side == chess.Red) {
			return invalid("请选择轮到自己走棋的历史局面")
		}
		if !g.Undo(len(g.Moves) - ply) {
			return invalid("无法回到这个局面")
		}
		return nil
	}
	if p := r.request; p != nil {
		if c.Action == "decline" {
			r.request = nil
			return nil
		}
		if c.Action != "accept" || p.By == side.String() {
			return invalid("请先处理当前请求")
		}
		switch p.Kind {
		case "undo":
			g.Undo(p.Count)
		case "reset":
			r.first = -r.first
			r.game = chess.New()
			r.away = [2]bool{}
			r.throws = [2]toss{}
		case "draw":
			g.Finish(0, "agreed")
		}
		r.request = nil
		return nil
	}
	switch c.Action {
	case "move":
		if g.Result != "" || side != g.Position.Turn || c.Move == nil || !g.Play(*c.Move) {
			return invalid("当前不能这样走")
		}
		r.away[seatIndex(side)] = false
	case "level":
		if r.mode != "ai" || !chess.ValidLevel(c.Level) {
			return invalid("无效的难度")
		}
		r.level = c.Level
	case "reset":
		if r.mode == "lan" {
			r.request = &proposal{Kind: "reset", By: side.String()}
		} else {
			if c.Side != "red" && c.Side != "black" {
				return invalid("请选择先后手")
			}
			r.first = chess.Red
			if c.Side == "black" {
				r.first = chess.Black
			}
			r.game = chess.New()
			r.throws = [2]toss{}
		}
	case "undo":
		n := r.undoCount(side)
		if n == 0 {
			return invalid("暂无可撤回的操作")
		}
		if r.mode == "lan" {
			r.request = &proposal{Kind: "undo", By: side.String(), Count: n}
		} else {
			g.Undo(n)
		}
	case "draw":
		if r.mode != "lan" || g.Result != "" {
			return invalid("当前无法提和")
		}
		r.request = &proposal{Kind: "draw", By: side.String()}
	case "resign":
		if g.Result != "" {
			return invalid("本局已结束")
		}
		g.Finish(-side, "resigned")
	default:
		return invalid("未知操作")
	}
	return nil
}

// wait returns no body on timeout. The caller immediately reconnects with
// its last version. Writes that change the board require the same version.
func (h *hub) do(ctx context.Context, player string, c command) (*snapshot, *problem) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.Action == "create" {
		r, err := h.create(c, player)
		if err != nil {
			return nil, err
		}
		return r.view(r.first), nil
	}
	r := h.rooms[c.Room]
	missing := &problem{http.StatusNotFound, "房间不存在或已过期"}
	if r == nil {
		return nil, missing
	}
	side := r.side(player)
	if c.Action == "join" {
		if r.mode != "lan" || r.closed {
			return nil, missing
		}
		if side == 0 {
			if r.ready() {
				return nil, &problem{http.StatusConflict, "房间已有两位参与者"}
			}
			r.guest = player
			side = -r.first
			h.publish(r, "join")
		}
		if c.Previous != r.code {
			h.detach(c.Previous, player)
		}
	}
	if side == 0 {
		return nil, &problem{http.StatusForbidden, "当前窗口没有该房间的席位"}
	}
	r.active = time.Now()
	switch c.Action {
	case "coach":
		if r.mode != "ai" || r.closed || r.game.Result != "" || side != r.game.Position.Turn {
			return nil, invalid("只能在自己的回合使用人机教学")
		}
		if c.Version != r.version {
			return nil, &problem{http.StatusConflict, "局面已变化"}
		}
		if r.coach == nil {
			work := r.game.Coach()
			r.coach = sync.OnceValue(func() chess.Advice {
				h.workers <- struct{}{}
				defer func() { <-h.workers }()
				return work()
			})
		}
		// A request never publishes a move. Compute at most once for this
		// version, outside the hub lock, and discard stale results.
		read := r.coach
		h.mu.Unlock()
		advice := read()
		h.mu.Lock()
		if h.rooms[c.Room] != r || r.version != c.Version {
			return nil, &problem{http.StatusConflict, "局面已变化"}
		}
		v := r.view(side)
		v.Advice = &advice
		return v, nil
	case "wait":
		if c.Version == r.version && c.Seen == r.sequence {
			changed := r.changed
			h.mu.Unlock()
			timer := time.NewTimer(16 * time.Second)
			var update bool
			select {
			case <-changed:
				update = true
			case <-ctx.Done():
			case <-timer.C:
			}
			timer.Stop()
			h.mu.Lock()
			if !update {
				return nil, nil
			}
			if h.rooms[c.Room] != r {
				return nil, missing
			}
			side = r.side(player)
		}
	case "away", "back":
		if err := r.setAway(side, c.Action == "away"); err != nil {
			return nil, err
		}
	case "tomato":
		if err := r.tomato(side); err != nil {
			return nil, err
		}
	case "state", "join":
	default:
		if c.Version != r.version && !r.sameDecision(c) {
			return nil, &problem{http.StatusConflict, "数据已变化，请稍后再试"}
		}
		if err := r.act(c, side); err != nil {
			return nil, err
		}
		h.publish(r, c.Action)
		side = r.side(player)
	}
	return r.view(side), nil
}
