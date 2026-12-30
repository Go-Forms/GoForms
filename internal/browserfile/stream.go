//go:build js && wasm

// Package browserfile bridges browser file promises without depending on
// Fyne or a DOM. Its tests run under Node as well as in a browser.
package browserfile

import (
	"errors"
	"syscall/js"
)

// Await runs only in a worker. It must yield to the JS event loop
// so the Promise can complete. Both callbacks are released on either result.
func Await(promise js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	ch := make(chan result, 1)
	success := js.FuncOf(func(_ js.Value, args []js.Value) any {
		value := js.Undefined()
		if len(args) > 0 {
			value = args[0]
		}
		ch <- result{value: value}
		return nil
	})
	defer success.Release()
	failure := js.FuncOf(func(_ js.Value, args []js.Value) any {
		reason := "browser file operation failed"
		if len(args) > 0 {
			reason = js.Global().Get("String").Invoke(args[0]).String()
		}
		ch <- result{err: errors.New(reason)}
		return nil
	})
	defer failure.Release()
	promise.Call("then", success, failure)
	r := <-ch
	return r.value, r.err
}

// Write reports success only after the browser has closed the stream.
func Write(writable, buf js.Value) error {
	stream, err := Await(writable)
	if err != nil {
		return err
	}
	if !stream.Truthy() {
		return errors.New("browser returned no writable stream")
	}
	if _, err = Await(stream.Call("write", buf)); err != nil {
		return err
	}
	_, err = Await(stream.Call("close"))
	return err
}
