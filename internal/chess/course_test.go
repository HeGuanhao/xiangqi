package chess

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestCourseOnRealBoards(t *testing.T) {
	all := Course()
	if len(all) < 18 || len(all) != len(plans) {
		t.Fatalf("unexpected curriculum length %d", len(all))
	}
	ids := make(map[string]bool)
	seen := make(map[string]bool)
	for i, lesson := range all {
		if ids[lesson.ID] || lesson.ID == "" || lesson.Chapter == "" || lesson.Title == "" || len(lesson.Steps) == 0 {
			t.Fatalf("incomplete or duplicate lesson %q", lesson.ID)
		}
		ids[lesson.ID] = true
		t.Run(lesson.ID, func(t *testing.T) {
			g := start(lessonPosition(plans[i].setup))
			for j, step := range lesson.Steps {
				if j == 0 && step.Reply != nil {
					t.Fatal("first exercise should have no previous move")
				}
				if j > 0 {
					if step.Reply == nil || !g.Play(step.Reply.Move) || g.Moves[len(g.Moves)-1] != *step.Reply {
						t.Fatal("illegal black reply")
					}
				}
				if step.Goal == "" || step.Rule == "" || step.Hint == "" || step.Why == "" {
					t.Fatal("missing teaching text")
				}
				if g.Position.String() != step.Board || g.Check != step.Check || g.Position.Turn != Red ||
					g.Result != "" || g.Position.InCheck(Black) || !slices.Equal(g.Legal, step.Legal) {
					t.Fatal("exercise and normal game have different states")
				}
				if len(step.Answers) == 0 {
					t.Fatal("no solution")
				}
				for _, solution := range step.Answers {
					if !g.Play(solution.Move) || g.Moves[len(g.Moves)-1] != solution || (g.Result == "mate") != step.Mate {
						t.Fatalf("invalid solution %+v", solution)
					}
					seen[solution.Piece] = true
					if !g.Undo(1) {
						t.Fatal("cannot retry")
					}
				}
				if !g.Play(step.Answers[0].Move) {
					t.Fatal("cannot continue")
				}
			}
		})
	}
	for _, v := range strings.Split("KABNRCP", "") {
		if !seen[v] {
			t.Errorf("no lesson for %s", v)
		}
	}
}

func TestCourseLearningGoals(t *testing.T) {
	steps := make(map[string]LessonStep)
	for _, l := range Course() {
		steps[l.ID] = l.Steps[0]
	}
	for _, tc := range []struct {
		id, move string
		legal    bool
	}{
		{"first", "E7-E6", true}, {"first", "E7-F7", false},
		{"crossing", "E5-F5", true}, {"facing", "E5-F5", false},
		{"rook", "B8-B2", false}, {"leg", "E7-F5", false}, {"leg", "E7-G6", true},
		{"screen", "B8-B5", false}, {"screen", "B8-B2", true},
		{"eye", "E8-C6", false}, {"eye", "E8-G6", true},
		{"escape", "E10-D10", false}, {"escape", "E10-F10", true},
		{"block", "D10-E9", true},
	} {
		if slices.Contains(steps[tc.id].Legal, lessonMove(tc.move)) != tc.legal {
			t.Errorf("wrong legal status for %s %s", tc.id, tc.move)
		}
	}
	for _, id := range []string{"check", "mate"} {
		s := steps[id]
		found := []Move{}
		for _, m := range s.Legal {
			p := fromRows(Red, s.Board)
			p.push(m)
			if p.InCheck(Black) && (id == "check" || len(p.Legal()) == 0) {
				found = append(found, m)
			}
		}
		var got []Move
		for _, record := range s.Answers {
			got = append(got, record.Move)
		}
		t.Logf("%s answers %v", id, got)
		if !reflect.DeepEqual(got, found) || id == "check" && len(got) != 2 || id == "mate" && !s.Mate {
			t.Fatal("not all winning/checking answers accepted")
		}
	}
	if !steps["escape"].Check || !steps["block"].Check || steps["screen"].Answers[0].Taken != "r" {
		t.Fatal("expected real checks and cannon capture")
	}
}
