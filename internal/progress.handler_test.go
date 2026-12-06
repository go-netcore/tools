package internal

import (
	"errors"
	"sync"
	"testing"

	"github.com/go-netcore/core"
)

func TestProgressHandlerConcurrentAddAndRender(t *testing.T) {
	progress := core.New[*ProgressHandler]()
	progress.Init("head", "name", 200)

	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		for index := 0; index < 200; index++ {
			progress.Add(1)
		}
	}()
	go func() {
		defer wait.Done()
		for index := 0; index < 40; index++ {
			_ = progress.Head()
			_ = progress.Name()
			_ = progress.Current()
			_ = progress.Total()
			_ = progress.Percent()
			_ = progress.Enable()
			_ = progress.Complete()
			_ = progress.Error()
			progress.Print()
		}
	}()
	wait.Wait()
	progress.Finish()
	if !progress.Complete() || progress.Percent() != 100 {
		t.Fatalf("progress did not finish: complete=%v percent=%d", progress.Complete(), progress.Percent())
	}
}

func TestProgressHandlerFailureCompletesRenderer(t *testing.T) {
	progress := core.New[*ProgressHandler]()
	progress.Init("head", "name", 10)
	expected := errors.New("generation failed")
	progress.Fail(expected)
	if !progress.Complete() {
		t.Fatal("failed progress is not complete")
	}
	if progress.Error() != expected.Error() {
		t.Fatalf("error = %q", progress.Error())
	}
}
