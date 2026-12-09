//go:build js

package main

import (
	"fmt"
	"syscall/js"
)

// webBuild reports whether Pingo is running in a browser (GOOS=js), where
// there is no file dialog, no home directory and no local AI model.
const webBuild = true

// saveExport hands the file to the browser as a download. Browsers have no
// save dialog an app can open, so the file goes to the Downloads folder.
func saveExport(defaultName, _, _, content string) {
	data := []byte(content)
	arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(arr, data)

	blob := js.Global().Get("Blob").New(
		[]any{arr},
		map[string]any{"type": "text/plain;charset=utf-8"},
	)
	url := js.Global().Get("URL").Call("createObjectURL", blob)

	doc := js.Global().Get("document")
	a := doc.Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", defaultName)
	doc.Get("body").Call("appendChild", a)
	a.Call("click")
	a.Call("remove")
	// Revoke later: some browsers read the blob after click() returns.
	var revoke js.Func
	revoke = js.FuncOf(func(js.Value, []js.Value) any {
		js.Global().Get("URL").Call("revokeObjectURL", url)
		revoke.Release()
		return nil
	})
	js.Global().Call("setTimeout", revoke, 10000)

	exportStatus.Set(fmt.Sprintf("Downloaded %s", defaultName))
}
