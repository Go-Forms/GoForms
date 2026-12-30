//go:build js && wasm

package browserfile

import (
	"syscall/js"
	"testing"
)

// Use real Promises but a memory-only stream. There is no system
// file picker and no user permission involved in this test.
func TestWASMFileStreamReportsWriteAndCloseErrors(t *testing.T) {
	promise := js.Global().Get("Promise")
	for _, fail := range []string{"", "open", "write", "close"} {
		name := "success"
		if fail != "" {
			name = "fail-" + fail
		}
		t.Run(name, func(t *testing.T) {
			var calls string
			stream := js.Global().Get("Object").New()
			stage := func(name string, value js.Value) js.Value {
				calls += name + " "
				if name == fail {
					return promise.Call("reject", name)
				}
				return promise.Call("resolve", value)
			}
			write := js.FuncOf(func(_ js.Value, args []js.Value) any {
				if len(args) != 1 || args[0].Length() != 1 || args[0].Index(0).Int() != 42 {
					t.Error("wrong data")
				}
				return stage("write", js.Undefined())
			})
			defer write.Release()
			closeStream := js.FuncOf(func(js.Value, []js.Value) any {
				return stage("close", js.Undefined())
			})
			defer closeStream.Release()
			stream.Set("write", write)
			stream.Set("close", closeStream)
			data := js.Global().Get("Uint8Array").New(1)
			data.SetIndex(0, 42)
			err := Write(stage("open", stream), data)
			if fail == "" && err != nil || fail != "" && (err == nil || err.Error() != fail) {
				t.Fatalf("failure at %q, got %v", fail, err)
			}
			want := "open write close "
			if fail == "open" {
				want = "open "
			} else if fail == "write" {
				want = "open write "
			}
			if calls != want {
				t.Fatalf("stream calls %q, want %q", calls, want)
			}
		})
	}
}
