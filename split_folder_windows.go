package main

import (
	"syscall"
	"unsafe"
)

var (
	fileOpenDialogClass = syscall.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde,
		Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	fileOpenDialogID = syscall.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768,
		Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	shellItemID = syscall.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee,
		Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
)

// The fields match the Windows SDK's IFileDialog vtable, including IModalWindow::Show.
type folderDialog struct {
	methods *struct {
		_             [2]uintptr
		release, show uintptr
		_             [5]uintptr
		setOptions    uintptr
		getOptions    uintptr
		_             uintptr
		setFolder     uintptr
		_             [4]uintptr
		setTitle      uintptr
		_             [2]uintptr
		getResult     uintptr
	}
}

type folderItem struct {
	methods *struct {
		_              [2]uintptr
		release        uintptr
		_              [2]uintptr
		getDisplayName uintptr
	}
}

func (a *app) selectSplitFolder(initial string) string {
	if !a.beginFileDialog() {
		return ""
	}
	defer func() { a.fileDialogActive = false }()

	const (
		apartmentThreaded = 0x2
		inProcessServer   = 0x1
		noChangeDir       = 0x8
		pickFolders       = 0x20
		forceFileSystem   = 0x40
		pathMustExist     = 0x800
		cancelled         = 0x800704c7 // HRESULT_FROM_WIN32(ERROR_CANCELLED)
		fileSystemPath    = 0x80058000 // SIGDN_FILESYSPATH
	)
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, apartmentThreaded)
	if int32(hr) < 0 {
		a.reportUI(uiSplitFolderUnavailable)
		return ""
	}
	defer ole.NewProc("CoUninitialize").Call()

	var dialog *folderDialog
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&fileOpenDialogClass)), 0,
		inProcessServer, uintptr(unsafe.Pointer(&fileOpenDialogID)), uintptr(unsafe.Pointer(&dialog)))
	if int32(hr) < 0 {
		a.reportUI(uiSplitFolderUnavailable)
		return ""
	}
	defer syscall.SyscallN(dialog.methods.release, uintptr(unsafe.Pointer(dialog)))

	var options uint32
	hr, _, _ = syscall.SyscallN(dialog.methods.getOptions, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&options)))
	if int32(hr) >= 0 {
		options |= noChangeDir | pickFolders | forceFileSystem | pathMustExist
		hr, _, _ = syscall.SyscallN(dialog.methods.setOptions, uintptr(unsafe.Pointer(dialog)), uintptr(options))
	}
	if int32(hr) < 0 {
		a.reportUI(uiSplitFolderUnavailable)
		return ""
	}
	syscall.SyscallN(dialog.methods.setTitle, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(wideString(a.uiText(uiSplitFolderTitle)))))
	if initial != "" {
		var folder *folderItem
		shell := syscall.NewLazyDLL("shell32.dll")
		hr, _, _ = shell.NewProc("SHCreateItemFromParsingName").Call(uintptr(unsafe.Pointer(wideString(initial))), 0,
			uintptr(unsafe.Pointer(&shellItemID)), uintptr(unsafe.Pointer(&folder)))
		if int32(hr) >= 0 {
			syscall.SyscallN(dialog.methods.setFolder, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(folder)))
			syscall.SyscallN(folder.methods.release, uintptr(unsafe.Pointer(folder)))
		}
	}

	hr, _, _ = syscall.SyscallN(dialog.methods.show, uintptr(unsafe.Pointer(dialog)), a.window)
	if uint32(hr) == cancelled {
		return ""
	}
	if int32(hr) < 0 {
		a.reportUI(uiSplitFolderUnavailable)
		return ""
	}

	var selected *folderItem
	hr, _, _ = syscall.SyscallN(dialog.methods.getResult, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&selected)))
	if int32(hr) < 0 {
		a.reportUI(uiSelectExistingFolder)
		return ""
	}
	defer syscall.SyscallN(selected.methods.release, uintptr(unsafe.Pointer(selected)))

	var path *uint16
	hr, _, _ = syscall.SyscallN(selected.methods.getDisplayName, uintptr(unsafe.Pointer(selected)), fileSystemPath, uintptr(unsafe.Pointer(&path)))
	if int32(hr) < 0 || path == nil {
		a.reportUI(uiSelectExistingFolder)
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(path)))
	length := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(path), length*2)) != 0 {
		length++
	}
	return syscall.UTF16ToString(unsafe.Slice(path, length))
}
