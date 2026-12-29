package chess

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Lessons are read-only positions. Nothing the learner does here can alter
// a Game in the room hub. The desktop app and LAN guests use the same course.
type Lesson struct {
	ID      string       `json:"id"`
	Chapter string       `json:"chapter"`
	Title   string       `json:"title"`
	Zone    string       `json:"zone,omitempty"`
	Steps   []LessonStep `json:"steps"`
}

type LessonStep struct {
	Goal    string   `json:"goal"`
	Rule    string   `json:"rule"`
	Hint    string   `json:"hint"`
	Why     string   `json:"why"`
	Board   string   `json:"board"`
	Check   bool     `json:"check,omitempty"`
	Legal   []Move   `json:"legal"`
	Answers []Record `json:"answers"`
	Reply   *Record  `json:"reply,omitempty"`
	Mate    bool     `json:"mate,omitempty"`
}

type lessonPlan struct {
	id, chapter, title string
	zone, setup        string
	steps              []exercise
}

type exercise struct {
	goal, rule, hint, why string
	answer, reply         string
}

// Only bundled lesson plans reach this parser. A square uses the printed
// sheet coordinates. Piece letters are identical to Position.String().
func squareAt(s string) int {
	if len(s) < 2 || s[0] < 'A' || s[0] > 'I' {
		panic("invalid lesson square: " + s)
	}
	row, err := strconv.Atoi(s[1:])
	if err != nil || row < 1 || row > 10 {
		panic("invalid lesson row: " + s)
	}
	return 9*(row-1) + int(s[0]-'A')
}

func lessonMove(s string) Move {
	from, to, ok := strings.Cut(s, "-")
	if !ok {
		panic("invalid lesson move: " + s)
	}
	return Move{squareAt(from), squareAt(to)}
}

func lessonPosition(setup string) Position {
	if setup == "initial" {
		return Initial()
	}
	grid := []byte(strings.Repeat(".", 90))
	for _, item := range strings.Fields(setup) {
		i := squareAt(item[1:])
		if grid[i] != '.' || item[0] == '.' || strings.IndexByte(symbols, item[0]) < 0 {
			panic("invalid lesson piece: " + item)
		}
		grid[i] = item[0]
	}
	board := string(grid)
	if strings.Count(board, "k") != 1 || strings.Count(board, "K") != 1 {
		panic("missing or duplicate general: " + setup)
	}
	return fromRows(Red, board)
}

// For open-ended goals accept every solution. For example, either file
// or rank can give check in the rook lesson. Each solution has its own cue.
func compileLesson(plan lessonPlan) Lesson {
	lesson := Lesson{ID: plan.id, Chapter: plan.chapter, Title: plan.title, Zone: plan.zone}
	game := start(lessonPosition(plan.setup))
	var reply *Record
	for i, ex := range plan.steps {
		if game.Result != "" || game.Position.Turn != Red || game.Position.InCheck(Black) {
			panic(fmt.Sprintf("invalid lesson position %s/%d", plan.id, i))
		}
		step := LessonStep{
			Goal: ex.goal, Rule: ex.rule, Hint: ex.hint, Why: ex.why,
			Board: game.Position.String(), Check: game.Check, Legal: game.Legal, Reply: reply,
		}
		var target Move
		if ex.answer != "check" && ex.answer != "mate" {
			target = lessonMove(ex.answer)
		}
		for _, move := range step.Legal {
			if target != (Move{}) && move != target {
				continue
			}
			test := start(game.Position)
			test.Play(move)
			if ex.answer == "check" && !test.Check || ex.answer == "mate" && test.Result != "mate" {
				continue
			}
			step.Answers = append(step.Answers, test.Moves[0])
			step.Mate = test.Result == "mate"
		}
		if len(step.Answers) == 0 || (i+1 < len(plan.steps)) != (ex.reply != "") {
			panic(fmt.Sprintf("unsolvable lesson or missing reply %s/%d", plan.id, i))
		}
		lesson.Steps = append(lesson.Steps, step)
		if ex.reply != "" {
			if len(step.Answers) != 1 || !game.Play(target) || !game.Play(lessonMove(ex.reply)) {
				panic("invalid lesson continuation: " + plan.id)
			}
			last := game.Moves[len(game.Moves)-1]
			reply = &last
		}
	}
	return lesson
}

var bundledCourse = sync.OnceValue(func() []Lesson {
	lessons := make([]Lesson, 0, len(plans))
	for _, plan := range plans {
		lessons = append(lessons, compileLesson(plan))
	}
	return lessons
})

// Course builds the teaching positions once, using exactly the legal moves
// and checkmate conditions of a regular game.
func Course() []Lesson { return bundledCourse() }
