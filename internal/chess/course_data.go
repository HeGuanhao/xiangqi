package chess

// Each small diagram isolates one decision. In the last lesson we put the
// pieces back on the full board and let the learner play a short opening.
const (
	firstSteps = "从第一步开始"
	attack     = "学会用车、马、炮"
	defense    = "保护自己的帅"
	finish     = "将军与实战"
)

var plans = []lessonPlan{
	{
		id: "first", chapter: firstSteps, title: "走出第一步",
		setup: "kE1 KE10 PE7",
		steps: []exercise{{
			goal:   "把红兵向上走一格",
			rule:   "你执红，要守住红帅，设法将死黑将。红方先走，点红色的「兵」，再点它上面的绿点。",
			hint:   "红兵在红帅上方。点一下「兵」，就能看到它能走到哪里。",
			answer: "E7-E6",
			why:    "你走出了第一步！双方轮流走，每次只动一枚棋子。实战里现在轮到黑方。",
		}},
	},
	{
		id: "capture", chapter: firstSteps, title: "吃掉第一枚棋子",
		zone: "river", setup: "kE1 KE10 PE6 pE5",
		steps: []exercise{{
			goal:   "用红兵吃掉对面的黑卒",
			rule:   "选中兵，再点能走到的黑子。它会被拿掉，你的兵会停在它的位置。",
			hint:   "第 5 行和第 6 行之间是河界。点红兵，再点河对面的「卒」。",
			answer: "E6-E5",
			why:    "红兵吃掉了黑卒，也过了河。红方叫兵，黑方叫卒，走法相同，前进方向相反。",
		}},
	},
	{
		id: "crossing", chapter: firstSteps, title: "过河以后",
		zone: "river", setup: "kE1 KD10 PE5 nF5",
		steps: []exercise{{
			goal:   "用过河的红兵吃掉黑马",
			rule:   "过河前，兵只能向前一步。过河后，也能向左或向右走一步。兵始终不能后退。",
			hint:   "黑马在红兵右边。它们在同一行，横着走一步就够了。",
			answer: "E5-F5",
			why:    "过河的兵可以向前、向左或向右吃子，走法和吃法一样。",
		}},
	},
	{
		id: "rook", chapter: attack, title: "车走直线",
		setup: "kE1 KF10 RB8 nB4 cB2",
		steps: []exercise{{
			goal:   "用红车吃掉黑马",
			rule:   "车（读 jū）可以横走或竖走，距离不限。路上有棋子时，车不能越过去。",
			hint:   "从红车一直向上看。先遇到的是马，它挡住了更远的炮。",
			answer: "B8-B4",
			why:    "一口气走了四格。车最喜欢通畅的直线，前面还有黑炮，下次记得看看它会不会跑。",
		}},
	},
	{
		id: "horse", chapter: attack, title: "马走日",
		setup: "kE1 KF10 NB10 nC8",
		steps: []exercise{{
			goal:   "用红马吃掉黑马",
			rule:   "马的起点和终点像「日」字的两个对角。先数两格，再往旁边数一格，一步走完。",
			hint:   "从红马往上数两格，再往右数一格。只需要点起点和终点。",
			answer: "B10-C8",
			why:    "马也能横着数两格，再向上或向下数一格。接下来看看，为什么有时会跳不过去。",
		}},
	},
	{
		id: "leg", chapter: attack, title: "当心蹩马腿",
		setup: "kE1 KE10 NE7 PE6 nF5 cG6",
		steps: []exercise{{
			goal:   "找出红马能吃的那枚黑子",
			rule:   "看马要走两格的方向。紧挨着马的第一格如果有棋子，这条路就被堵住了。",
			hint:   "马正上方的红兵挡着向上的路。向右的第一格是空的，再看右上方。",
			answer: "E7-G6",
			why:    "向右的马腿是空的，所以能吃炮。向上的马腿被兵挡住了，不能吃黑马。",
		}},
	},
	{
		id: "cannon", chapter: attack, title: "炮的平移",
		setup: "kE1 KE10 PE7 CH8",
		steps: []exercise{{
			goal:   "把红炮横着移到中间一列",
			rule:   "不吃子时，炮和车一样走直线，不能越过别的棋子。中间一列标着字母 E。",
			hint:   "从红炮向左，停在红兵正下方的空格。炮和兵会排成一列。",
			answer: "H8-E8",
			why:    "横着走叫「平」。这步叫炮二平五。先学会走就好，暂时不用背棋谱。",
		}},
	},
	{
		id: "screen", chapter: attack, title: "隔一子打炮",
		setup: "kE1 KF10 CB8 nB5 rB2",
		steps: []exercise{{
			goal:   "用红炮吃掉黑车",
			rule:   "炮吃子时，起点和目标之间必须正好隔一枚棋子。这枚棋子叫炮架，红黑都可以。",
			hint:   "从红炮往上看，先遇到马，再遇到车。马当炮架，留在原地。",
			answer: "B8-B2",
			why:    "黑马帮你搭了炮架。炮吃的是远处的车。没有炮架，或中间隔了两枚，都打不到。",
		}},
	},
	{
		id: "elephant", chapter: defense, title: "相走田",
		zone: "river", setup: "kD1 KE10 BC10",
		steps: []exercise{{
			goal:   "让红相斜着走到帅的正上方",
			rule:   "红相和黑象都沿斜线走两格，像「田」字的两个对角。它们都不能过河。",
			hint:   "从红相向右上方斜走两格，终点和红帅在同一列。",
			answer: "C10-E8",
			why:    "红相守在了中路。相活动的范围只有自己这一半棋盘，主要负责防守。",
		}},
	},
	{
		id: "eye", chapter: defense, title: "别塞住象眼",
		setup: "kE1 KF10 BE8 nD7 rC6 cG6",
		steps: []exercise{{
			goal:   "找出红相能吃的那枚黑子",
			rule:   "相沿斜线走两格，中间那一格叫象眼。无论红子还是黑子，占住象眼都会挡路。",
			hint:   "左上方有黑马塞住象眼，右上方的象眼是空的。",
			answer: "E8-G6",
			why:    "右边的路通着，相就能吃炮。左边的马挡住了相，所以它够不到黑车。",
		}},
	},
	{
		id: "guard", chapter: defense, title: "仕守九宫",
		zone: "palace", setup: "kD1 KE10 AD10",
		steps: []exercise{{
			goal:   "把红仕移到九宫正中央",
			rule:   "底部浅色的九个格子叫九宫。红仕和黑士只能在自己的九宫里，每次斜走一格。",
			hint:   "从红仕向右上方走一格，停到红帅面前。",
			answer: "D10-E9",
			why:    "中间的仕可以照看九宫的四个角。仕和相都走斜线，但仕只走一格。",
		}},
	},
	{
		id: "king", chapter: defense, title: "帅走一步",
		zone: "palace", setup: "kD1 KE10",
		steps: []exercise{{
			goal:   "让红帅往前走一步",
			rule:   "你要保护红帅，对方要保护黑将。将和帅都在自己的九宫里，每次横走或竖走一格。",
			hint:   "点红帅，再点它正上方的格子。帅不能像仕那样斜着走。",
			answer: "E10-E9",
			why:    "帅走到了九宫中央。注意看黑将在哪一列，将和帅之间还有一条特别的规则。",
		}},
	},
	{
		id: "facing", chapter: defense, title: "将帅不能照面",
		setup: "kE1 KE10 PE5 nF5",
		steps: []exercise{{
			goal:   "走一步红兵，不能让将帅直接面对面",
			rule:   "还记得过河兵能横着吃马吗？这次将和帅在同一列，中间只有这个兵。试试看。",
			hint:   "如果兵横着去吃马，将和帅中间就空了。让兵沿着原来那一列向前走吧。",
			answer: "E5-E4",
			why:    "你守住了中路。将帅在同一列时，中间必须有棋子隔开，所以这次不能横着吃马。",
		}},
	},
	{
		id: "check", chapter: finish, title: "试着将军",
		setup: "kE1 KD10 RB6",
		steps: []exercise{{
			goal:   "把红车放到能直接攻击黑将的位置",
			rule:   "下一步能直接吃到对方的将，就叫「将军」。只要红车和黑将排成一条畅通的直线就行。",
			hint:   "可以把红车移到黑将那一列，也可以移到黑将那一行。两种走法都算对。",
			answer: "check",
			why:    "将军了！黑方现在必须先解除威胁。只要还有办法脱身，棋就没下完。",
		}},
	},
	{
		id: "escape", chapter: finish, title: "被将军了怎么办",
		zone: "palace", setup: "kD1 KE10 rE6",
		steps: []exercise{{
			goal:   "让红帅离开黑车的攻击线",
			rule:   "黑车正在将军。先找一个安全的格子。向前还在车的路线上，向左又会和黑将照面。",
			hint:   "看看九宫右下角。它不在黑车那一列，也不在黑将那一列。",
			answer: "E10-F10",
			why:    "帅往右一步就安全了。遇到将军，先检查能否躲开、挡住，或吃掉发起攻击的棋子。",
		}},
	},
	{
		id: "block", chapter: finish, title: "用别的棋子挡住",
		zone: "palace", setup: "kD1 KE10 AD10 rE4",
		steps: []exercise{{
			goal:   "这次别动帅，用仕挡住黑车",
			rule:   "车沿直线攻击。让仕走到车和帅之间，黑车的路就被截断了。",
			hint:   "点红仕，再点帅正上方的格子。看看黑车和帅之间多了什么。",
			answer: "D10-E9",
			why:    "这一手叫应将。注意，挡车的方法不能照搬去挡炮，放一枚子有时反而会给对方搭炮架。",
		}},
	},
	{
		id: "mate", chapter: finish, title: "两辆车一起将死",
		setup: "kE1 KE10 PE7 RA2 RI5",
		steps: []exercise{{
			goal:   "用两辆红车配合，一步将死黑将",
			rule:   "左车已经封住了第 2 行。想一想，右车走到哪里，能将军又能封住黑将左右的出口？",
			hint:   "保持左车不动。把右车一直往上，和黑将放在同一行。",
			answer: "mate",
			why:    "右车控制第 1 行，左车封住第 2 行。黑将被将军且无路可走，你赢了！不用真的把将吃掉。",
		}},
	},
	{
		id: "opening", chapter: finish, title: "一起走三步开局",
		setup: "initial",
		steps: []exercise{
			{
				goal:   "第一步，把右边的炮平移到中路",
				rule:   "回到完整棋盘。开局有许多下法，这次练一种常见的。先让右炮瞄准中间的黑卒。",
				hint:   "右炮在 H8，往左平移三格，停在中间红兵的下方。",
				answer: "H8-E8", reply: "H1-G3",
				why: "这叫当头炮。中间的红兵是炮架，炮已经盯着黑方的中卒。",
			},
			{
				goal:   "第二步，让右马跳到右炮原位的左边",
				rule:   "黑方跳马保护中卒。我们也把右马向中间跳出来，顺便给角上的车让路。",
				hint:   "从右下方的红马往上数两格，再往左数一格，落点在红兵的下方。",
				answer: "H10-G8", reply: "I1-H1",
				why: "这步叫马二进三。你用上了第二枚棋子，也腾空了车旁边的位置。",
			},
			{
				goal:   "第三步，右下角的车向左移一格",
				rule:   "黑方也把车移了出来。把红车放到马刚才让出的位置，让它有路向前走。",
				hint:   "选最右下角的红车，点它左边的空格。再看看车前面是不是空了。",
				answer: "I10-H10",
				why:    "炮瞄中路，马往中间跳，车有了出路。开局先让几枚棋子都能发挥作用，不用死记这三步。",
			},
		},
	},
}
