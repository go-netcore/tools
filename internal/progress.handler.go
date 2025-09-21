package internal

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type ProgressHandler struct {
	head    string
	name    string
	current int
	total   int
	percent int
	symbol  string
	rate    string
	pattern string
	start   time.Time
	time    string
	enable  bool
	error   string
}

func (t *ProgressHandler) Ctor() {
	t.symbol = "█"
	t.pattern = "%-20s: [%-50s]% 3d%% %2s %d/%d"
}

func (t *ProgressHandler) CtorDefault(name string, total int) {
	t.symbol = "█"
	t.pattern = "%-20s: [%-50s]% 3d%% %2s %d/%d"
}

func (t *ProgressHandler) Head() string {
	return t.head
}

func (t *ProgressHandler) Name() string {
	return t.name
}

func (t *ProgressHandler) Start() {
	t.start = time.Now()
}

func (t *ProgressHandler) Add(val int) {
	if val > 0 {
		t.current += val
		t.percent = int((float64(t.current) / float64(t.total)) * 100)
		t.rate = strings.Repeat(t.symbol, t.percent/2)
	}
}
func (t *ProgressHandler) getTime() (s string) {
	u := time.Now().Sub(t.start).Seconds()
	h := int(u) / 3600
	m := int(u) % 3600 / 60
	if h > 0 {
		s += strconv.Itoa(h) + "h "
	}
	if h > 0 || m > 0 {
		s += strconv.Itoa(m) + "m "
	}
	s += strconv.Itoa(int(u)%60) + "s"
	return
}

func (t *ProgressHandler) Current() int {
	return t.current
}

func (t *ProgressHandler) Total() int {
	return t.total
}

func (t *ProgressHandler) Percent() int {
	return t.percent
}

func (t *ProgressHandler) Enable() bool {
	return t.enable
}

func (t *ProgressHandler) Complete() bool {
	return t.percent == 100 || t.error != ""
}

func (t *ProgressHandler) Print() {
	if t.error == "" {
		fmt.Println(t.head)
		fmt.Printf(t.pattern, t.name, t.rate, t.percent, t.getTime(), t.current, t.total)
	} else {
		fmt.Printf("%-20s: %s", t.name, t.error)
	}
}

func (t *ProgressHandler) Error() string {
	return t.error
}
