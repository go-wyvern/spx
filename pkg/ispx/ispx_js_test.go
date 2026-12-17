//go:build js && wasm

package ispx

import (
	"testing"
	"testing/synctest"
)

func TestLinkedEntryLifetime(t *testing.T) {
	isolateBrowser(t)
	synctest.Test(t, func(t *testing.T) {
		var count int
		resume := make(chan struct{})
		exited := make(chan struct{})
		go func() {
			Main(func() {
				count++
				if count == 2 {
					<-resume
				}
			})
			close(exited)
		}()
		synctest.Wait()
		if count != 0 {
			t.Fatal("entry ran during initialization")
		}
		if err := prepareProject(map[string][]byte{"assets/index.json": []byte("{}")}); err != nil {
			t.Fatal(err)
		}
		if _, err := runProject(); err != nil || count != 1 {
			t.Fatalf("first run: %v, count %d", err, count)
		}
		go func() {
			if _, err := runProject(); err != nil {
				t.Errorf("second run: %v", err)
			}
		}()
		synctest.Wait()
		if _, err := runProject(); err == nil || count != 2 {
			t.Fatal("started a second game while running")
		}
		if err := prepareProject(nil); err == nil {
			t.Fatal("changed configuration while running")
		}
		if err := disposeProject(); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		select {
		case <-exited:
			t.Fatal("disposed the runtime before game cleanup")
		default:
		}
		close(resume)
		<-exited
		if _, err := runProject(); err == nil {
			t.Fatal("reused a disposed entry")
		}
	})
}
