package internal

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ProgressHandler struct {
	mu       sync.RWMutex
	head     string
	name     string
	current  int
	total    int
	percent  int
	symbol   string
	rate     string
	pattern  string
	start    time.Time
	error    string
	enable   bool
	complete bool
}

func (t *ProgressHandler) Ctor() {
	t.symbol = "█"
	t.pattern = "%-20s: [%-50s]% 3d%% %2s %d/%d"
}

func (t *ProgressHandler) CtorDefault(name string, total int) {
	t.Ctor()
	t.Init(name, name, total)
}

func (t *ProgressHandler) Init(head, name string, total int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.symbol == "" {
		t.symbol = "█"
	}
	if t.pattern == "" {
		t.pattern = "%-20s: [%-50s]% 3d%% %2s %d/%d"
	}
	t.head = head
	t.name = name
	t.total = total
	t.current = 0
	t.percent = 0
	t.rate = ""
	t.error = ""
	t.complete = false
	t.enable = true
	t.start = time.Now()
}

func (t *ProgressHandler) Head() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.head
}

func (t *ProgressHandler) Name() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.name
}

func (t *ProgressHandler) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.start.IsZero() {
		t.start = time.Now()
	}
}

func (t *ProgressHandler) Add(value int) {
	if value <= 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.current += value
	if t.total > 0 {
		t.percent = int((float64(t.current) / float64(t.total)) * 100)
	} else {
		t.percent = 0
	}
	if t.percent < 0 {
		t.percent = 0
	}
	if t.percent > 100 {
		t.percent = 100
	}
	if t.symbol == "" {
		t.symbol = "█"
	}
	t.rate = strings.Repeat(t.symbol, t.percent/2)
}

func (t *ProgressHandler) getTimeLocked() string {
	if t.start.IsZero() {
		return "0s"
	}
	seconds := int(time.Since(t.start).Seconds())
	if seconds < 0 {
		seconds = 0
	}
	hours := seconds / 3600
	minutes := seconds % 3600 / 60
	seconds %= 60
	result := ""
	if hours > 0 {
		result += strconv.Itoa(hours) + "h "
	}
	if hours > 0 || minutes > 0 {
		result += strconv.Itoa(minutes) + "m "
	}
	return result + strconv.Itoa(seconds) + "s"
}

func (t *ProgressHandler) Current() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.current
}

func (t *ProgressHandler) Total() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.total
}

func (t *ProgressHandler) Percent() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.percent
}

func (t *ProgressHandler) Enable() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.enable
}

func (t *ProgressHandler) Complete() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.complete
}

func (t *ProgressHandler) Finish() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.total > 0 {
		t.current = t.total
		t.percent = 100
		if t.symbol == "" {
			t.symbol = "█"
		}
		t.rate = strings.Repeat(t.symbol, 50)
	}
	t.complete = true
}

func (t *ProgressHandler) Fail(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err != nil {
		t.error = err.Error()
	}
	t.complete = true
}

func (t *ProgressHandler) Print() {
	t.mu.RLock()
	head := t.head
	name := t.name
	rate := t.rate
	pattern := t.pattern
	percent := t.percent
	current := t.current
	total := t.total
	errorText := t.error
	elapsed := t.getTimeLocked()
	t.mu.RUnlock()

	if errorText != "" {
		fmt.Printf("%-20s: %s\n", name, errorText)
		return
	}
	if pattern == "" {
		pattern = "%-20s: [%-50s]% 3d%% %2s %d/%d"
	}
	fmt.Println(head)
	fmt.Printf(pattern, name, rate, percent, elapsed, current, total)
}

func (t *ProgressHandler) Error() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.error
}
