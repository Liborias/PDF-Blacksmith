# Guide input contract — 279
- Existing main loop: layoutAidsOutsideClick -> handleInput -> IsDialogMessage / DispatchMessage. Preserve temporary properties revision guard.
- handleInput currently handles proof, ruler corner WM_LBUTTONUP, hover/context, wheel, Escape and text/object keys. Do not consume child editor/IME/modal input.
- Existing comparison pointer path may activate a tab on down; pin owner by tab + revision/generation, not reader role; cancel if role/camera changes before release. Do not initiate secondary text editing from guide hit.
- Existing documentView.pointer and contentMove/canvasSelection manage capture. Integrate exactly once before generic canvas dispatch, not a second capture hook. Existing gesture wins; new guide hit wins over new object/text/page selection only on verified visible line.
- Active guide capture owns move/up, including crossing another viewport; invalid target means no commit. Clear ownership before ReleaseCapture; WM_CANCELMODE, WM_CAPTURECHANGED, Esc, tab/revision changes cancel. Release only own capture.
- Corner menu remains separate; ruler press alone creates nothing. Threshold and destination geometry checked in layoutGuideDrag. Ctrl sampled at down; locked lines can be selected but not moved/duplicated/deleted. Right context only on verified line, no hover menu.
- Native integration and actual capture behavior are not implemented here. Keep nativeGuideOverlayReady false. Next: native owner lifecycle + dispatcher integration and tests; no edits to Codex text code.
