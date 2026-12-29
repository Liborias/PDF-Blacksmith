"""Verify the exact review executable and exercise splitting and separations on Windows."""

from base64 import b64encode
import ctypes as c
from ctypes import wintypes as w
from hashlib import sha256
from io import BytesIO
import os
from pathlib import Path
from struct import unpack_from
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import monotonic, sleep
from zipfile import ZipFile


def unpack_runtime(artifact, sha, run):
    name = f"PDFBlacksmith-review-{sha[:12]}.exe"
    assert (artifact / "BUILD_INFO.txt").read_text().splitlines() == [
        f"Source commit: {sha}", f"Build run: {run}",
    ]
    exe = artifact / name
    data = exe.read_bytes()
    assert (artifact / "SHA256SUMS.txt").read_text().split() == [sha256(data).hexdigest(), name]
    assert data[:2] == b"MZ" and (artifact / "LICENSE-LUCIDE.txt").is_file()
    directory = data.rfind(b"PK\x05\x06")
    size, offset, comment = unpack_from("<IIH", data, directory + 12)
    start = directory - size - offset
    with ZipFile(BytesIO(data[start:directory + 22 + comment])) as runtime:
        assert runtime.testzip() is None
        for module in (
            "engine.py",
            "print_pdf_plan.py",
            "print_pdf_stage.py",
            "object_group.py",
            "layer_move.py",
            "text_group.py",
            "text_block.py",
            "object_placement.py",
            "page_inventory.py",
            "split_name_import.py",
            "color_conversion.py",
            "proof.py",
            "export_target_guard.py",
            "export_target_protocol.py",
            "export_target_probe.py",
        ):
            # Compare against the committed bytes. Windows may check text out with CRLF.
            assert runtime.read(module) == subprocess.check_output(["git", "show", f"{sha}:{module}"]), module
        runtime.extractall("verified-runtime")
    print(f"Verified EXE SHA-256 {sha256(data).hexdigest()} and embedded modules.", flush=True)


def select_folder_on_windows(dialog, edit, destination):
    script = r"""
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
$dialog = [System.Windows.Automation.AutomationElement]::FromHandle([IntPtr][long]$env:PB_DIALOG)
$name = [System.Windows.Automation.PropertyCondition]::new(
    [System.Windows.Automation.AutomationElement]::NameProperty,
    (Split-Path -Leaf $env:PB_DESTINATION))
$type = [System.Windows.Automation.PropertyCondition]::new(
    [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
    [System.Windows.Automation.ControlType]::ListItem)
$match = [System.Windows.Automation.AndCondition]::new($name, $type)
$folder = $dialog.FindFirst([System.Windows.Automation.TreeScope]::Descendants, $match)
if ($folder) {
    $select = $folder.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern)
    $select.Select()
    Write-Output 'Selected the destination in the Windows shell view.'
} else {
    $field = [System.Windows.Automation.AutomationElement]::FromHandle([IntPtr][long]$env:PB_EDIT)
    $value = $field.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern)
    $value.SetValue($env:PB_DESTINATION)
    Write-Output 'Entered the destination through the Windows shell path field.'
}
$buttonType = [System.Windows.Automation.PropertyCondition]::new(
    [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
    [System.Windows.Automation.ControlType]::Button)
$buttons = $dialog.FindAll([System.Windows.Automation.TreeScope]::Descendants, $buttonType)
foreach ($button in $buttons) {
    $caption = $button.Current.Name -replace '&', ''
    if ($button.Current.IsEnabled -and
        ($button.Current.AutomationId -eq '1' -or $caption -in @('Select Folder','Open','OK','Vybrat složku','Otevřít'))) {
        $pattern = $null
        if ($button.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern, [ref]$pattern)) {
            ([System.Windows.Automation.InvokePattern]$pattern).Invoke()
            Write-Output 'Invoked the Windows shell confirmation control.'
            exit 0
        }
    }
}
foreach ($button in $buttons) {
    Write-Output ('Shell button [{0}] {1}' -f $button.Current.AutomationId, $button.Current.Name)
}
exit 3
"""
    env = dict(os.environ, PB_DIALOG=str(dialog), PB_EDIT=str(edit), PB_DESTINATION=str(destination))
    encoded = b64encode(script.encode("utf-16-le")).decode("ascii")
    result = subprocess.run(["powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encoded],
                            env=env, timeout=30)
    assert result.returncode in (0, 3), "Windows UI Automation failed to select the destination"
    return result.returncode == 0


def check_native_split(exe, separation=False):
    from pikepdf import Pdf, parse_content_stream

    user = c.WinDLL("user32", use_last_error=True)
    callback = c.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)
    user.EnumWindows.argtypes = [callback, w.LPARAM]
    user.EnumChildWindows.argtypes = [w.HWND, callback, w.LPARAM]
    user.GetClassNameW.argtypes = [w.HWND, w.LPWSTR, c.c_int]
    user.GetWindowThreadProcessId.argtypes = [w.HWND, c.POINTER(w.DWORD)]
    user.GetDlgCtrlID.argtypes = [w.HWND]
    user.GetDlgItem.argtypes = [w.HWND, c.c_int]
    user.GetDlgItem.restype = w.HWND
    user.IsWindowVisible.argtypes = [w.HWND]
    user.IsWindowEnabled.argtypes = [w.HWND]
    user.SendMessageTimeoutW.argtypes = [w.HWND, w.UINT, w.WPARAM, w.LPARAM, w.UINT, w.UINT, c.POINTER(c.c_size_t)]
    user.SendMessageTimeoutW.restype = w.LPARAM
    user.PostMessageW.argtypes = [w.HWND, w.UINT, w.WPARAM, w.LPARAM]

    def windows(parent=None, *, include_hidden=False):
        result = []

        @callback
        def append(hwnd, _):
            if include_hidden or user.IsWindowVisible(hwnd):
                result.append(hwnd)
            return True

        if parent:
            user.EnumChildWindows(parent, append, 0)
        else:
            user.EnumWindows(append, 0)
        return result

    def class_name(window):
        name = c.create_unicode_buffer(128)
        user.GetClassNameW(window, name, len(name))
        return name.value

    def owned(cls, pid):
        for hwnd in windows():
            owner = w.DWORD()
            user.GetWindowThreadProcessId(hwnd, c.byref(owner))
            if owner.value == pid and class_name(hwnd) == cls:
                return hwnd
        return None

    def wait_for(probe, caption):
        deadline = monotonic() + 40
        while monotonic() < deadline:
            if value := probe():
                return value
            sleep(.12)
        raise AssertionError(caption)

    def caption(window):
        value = c.c_size_t()
        text = c.create_unicode_buffer(256)
        assert user.SendMessageTimeoutW(window, 0x000D, len(text), c.addressof(text),
                                        2, 1500, c.byref(value))
        return text.value

    def control(window, ident):
        return next((hwnd for hwnd in windows(window) if user.GetDlgCtrlID(hwnd) == ident
                     and user.IsWindowEnabled(hwnd)), None)

    def click(window, ident):
        hwnd = wait_for(lambda: control(window, ident), f"enabled control {ident}")
        assert user.PostMessageW(window, 0x0111, ident, hwnd)

    with TemporaryDirectory(prefix="blacksmith-split-") as directory:
        root = Path(directory)
        source = root / "strany.pdf"
        with Pdf.new() as pdf:
            for width in (300, 360, 420):
                pdf.add_blank_page(page_size=(width, 500))
            pdf.save(source)
        original = source.read_bytes()
        destination = root / "output"
        destination.mkdir()
        files = [destination / f"strany-strana-{index:03d}.pdf" for index in (1, 2, 3)]
        if separation:
            with Pdf.new() as pdf:
                from pikepdf import Dictionary, Name
                group = pdf.make_indirect(Dictionary(S=Name.Transparency, CS=Name.DeviceRGB))
                for index in range(16):
                    page = pdf.add_blank_page(page_size=(300, 500))
                    page.obj.Contents = pdf.make_stream(b"0.4 0.3 0.2 1 k 10 10 30 30 re f")
                    if index in (0, 1, 15):
                        page.obj.Group = group
                pdf.save(source)
            original = source.read_bytes()
        proc = subprocess.Popen([str(exe.resolve()), str(source)])
        try:
            window = wait_for(lambda: owned("PDFBlaksmithWindow", proc.pid), "application window")
            if separation:
                wait_for(lambda: caption(window).startswith(source.name + " ·"), "source document loaded")
                for index, suffix in enumerate(("gray", "rich_black", "k_cmyk")):
                    click(window, 106)
                    combo = wait_for(lambda: control(window, 2006), "visible separation choice")
                    before = caption(combo)
                    if index != 0 or "DeviceGray" not in before:
                        click(window, 2006)
                        popup = wait_for(lambda: owned("#32768", proc.pid), "native choice popup")
                        # Click the actual owner-drawn menu row using its screen bounds.
                        user.GetWindowRect.argtypes = [w.HWND, c.POINTER(w.RECT)]
                        bounds = w.RECT()
                        assert user.GetWindowRect(popup, c.byref(bounds))
                        x = (bounds.left + bounds.right) // 2
                        y = bounds.top + int((bounds.bottom - bounds.top) * (index + .5) / 3)
                        user.SetCursorPos.argtypes = [c.c_int, c.c_int]
                        assert user.SetCursorPos(x, y)
                        sleep(.2)
                        user.mouse_event(0x0002, 0, 0, 0, 0)
                        user.mouse_event(0x0004, 0, 0, 0, 0)
                        wait_for(lambda: not owned("#32768", proc.pid), "choice popup closed")
                        wait_for(lambda: caption(combo) != before, "choice caption changed")
                    print("Selected color mode:", caption(combo), flush=True)
                    value = c.c_size_t()
                    click(window, 142)
                    dialog = wait_for(lambda: owned("#32770", proc.pid), "save PDF dialog")
                    destination = root / (suffix + ".pdf")
                    print("Save dialog:", caption(dialog), [(user.GetDlgCtrlID(hwnd), class_name(hwnd), caption(hwnd)) for hwnd in windows(dialog)], flush=True)
                    def filename_field():
                        edits = [hwnd for hwnd in windows(dialog)
                                 if class_name(hwnd).lower() == "edit" and user.IsWindowEnabled(hwnd)]
                        native = next((hwnd for hwnd in edits if user.GetDlgCtrlID(hwnd) == 1001), None)
                        if native:
                            return native
                        filenames = [hwnd for hwnd in edits if caption(hwnd).lower().endswith(".pdf")]
                        return filenames[0] if len(filenames) == 1 else None

                    edit = wait_for(filename_field, "native save filename edit")
                    accept = wait_for(lambda: user.GetDlgItem(dialog, 1), "save button")
                    path = c.create_unicode_buffer(str(destination))
                    # Replace the filename using real keyboard input, not WM_SETTEXT.
                    user.SetForegroundWindow.argtypes = [w.HWND]
                    user.SetForegroundWindow(dialog)
                    user.SendMessageTimeoutW(edit, 0x00B1, 0, -1, 2, 1500, c.byref(value))
                    for char in str(destination):
                        assert user.SendMessageTimeoutW(edit, 0x0102, ord(char), 1, 2, 1500, c.byref(value))
                    assert caption(edit) == str(destination), caption(edit)
                    assert user.PostMessageW(accept, 0x00F5, 0, 0)
                    try:
                        wait_for(lambda: not owned("#32770", proc.pid), "save dialog closed")
                        wait_for(lambda: destination.is_file(), "converted PDF exists: " + suffix)
                        wait_for(lambda: caption(window).startswith(destination.name + " ·"), "active output tab: " + suffix)
                    except AssertionError:
                        print("Destination exists:", destination.is_file(), "files:", list(root.iterdir()), flush=True)
                        print("Main title:", caption(window), flush=True)
                        for hwnd in windows():
                            pid = w.DWORD()
                            user.GetWindowThreadProcessId(hwnd, c.byref(pid))
                            if pid.value == proc.pid:
                                print("Owned window:", class_name(hwnd), caption(hwnd), [(user.GetDlgCtrlID(child), class_name(child), caption(child)) for child in windows(hwnd)], flush=True)
                        raise
                    with Pdf.open(destination) as output:
                        assert len(output.pages) == 16
                        assert not output.check_pdf_syntax()
                        ops = [(list(args), str(op)) for args, op in parse_content_stream(output.pages[0])]
                        if suffix == "rich_black":
                            assert ([0, 0, 0, 1], "k") in ops, ops
                        elif suffix == "k_cmyk":
                            assert any(op == "k" for _, op in ops), ops
                            assert all(args[:3] == [0, 0, 0] for args, op in ops if op in ("k", "K")), ops
                        else:
                            assert any(op in ("g", "G") for _, op in ops), ops
                    assert source.read_bytes() == original
                    # Narrow workspaces can move inactive tabs into the overflow menu.
                    def tabs():
                        return [h for h in windows(window, include_hidden=True) if user.GetDlgCtrlID(h) == 450]
                    print("Document controls:", [(caption(h), bool(user.IsWindowVisible(h))) for h in tabs()], flush=True)
                    tab = wait_for(lambda: next((h for h in tabs()
                        if caption(h) == source.name and user.IsWindowEnabled(h)), None), "original tab")
                    assert user.PostMessageW(window, 0x0111, 450, tab)
                    wait_for(lambda: caption(window).startswith(source.name + " ·"), "original tab activation")
                    print("Native separation copy verified:", suffix, flush=True)
                return
            click(window, 135)  # Rozdělit PDF.
            wait_for(lambda: control(window, 137), "split panel")
            assert any(caption(hwnd) in ("Všechny strany", "All pages") for hwnd in windows(window)
                       if class_name(hwnd).lower() == "button"), "all pages should be selected by default"
            click(window, 137)
            dialog = wait_for(lambda: owned("#32770", proc.pid), "folder dialog")
            assert any(class_name(hwnd) in ("DirectUIHWND", "Breadcrumb Parent", "SHELLDLL_DefView")
                       for hwnd in windows(dialog)), "modern shell controls are missing"
            edit = wait_for(lambda: next((hwnd for hwnd in windows(dialog)
                                          if class_name(hwnd).lower() == "edit"), None), "folder path field")
            accept = wait_for(lambda: user.GetDlgItem(dialog, 1), "confirm folder button")
            if os.environ.get("RUNNER_OS") == "Windows":
                if not select_folder_on_windows(dialog, edit, destination):
                    assert user.IsWindowEnabled(accept) and user.IsWindowVisible(accept)
                    assert user.GetDlgCtrlID(accept) == 1
                    assert user.PostMessageW(accept, 0x00F5, 0, 0)  # BM_CLICK.
            else:
                path = c.create_unicode_buffer(str(destination))
                value = c.c_size_t()
                assert user.SendMessageTimeoutW(edit, 0x000C, 0, c.addressof(path), 2, 1500, c.byref(value))
                assert caption(edit) == str(destination)
                assert user.PostMessageW(dialog, 0x0111, 1, accept)
            try:
                wait_for(lambda: not owned("#32770", proc.pid), "close folder dialog")
            except AssertionError:
                print([(user.GetDlgCtrlID(hwnd), class_name(hwnd), caption(hwnd))
                       for hwnd in windows(dialog)], flush=True)
                raise
            wait_for(lambda: all(path.is_file() for path in files), "three split PDF files")
            for path, width in zip(files, (300, 360, 420), strict=True):
                with Pdf.open(path) as output:
                    assert len(output.pages) == 1 and output.pages[0].MediaBox[2] == width
                    assert not output.check_pdf_syntax()
            assert source.read_bytes() == original
            wait_for(lambda: control(window, 137), "split tools still available")
            click(window, 500)  # Objekty.
            wait_for(lambda: not control(window, 137), "another tool opens after split")
            print("The Windows folder picker split all three pages and editing tools stayed available.")
        finally:
            if proc.poll() is None:
                # The test app can still have PDF reader processes holding
                # fixture files. Stop its process tree before cleanup.
                subprocess.run(["taskkill.exe", "/PID", str(proc.pid), "/T", "/F"],
                               capture_output=True, timeout=15)
                if proc.poll() is None:
                    proc.terminate()
            proc.wait(timeout=15)


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8", errors="backslashreplace")
    sys.stderr.reconfigure(encoding="utf-8", errors="backslashreplace")
    if sys.argv[1] == "unpack":
        unpack_runtime(Path(sys.argv[2]), sys.argv[3], sys.argv[4])
    elif sys.argv[1] == "split":
        check_native_split(Path(sys.argv[2]))
    elif sys.argv[1] == "separation":
        check_native_split(Path(sys.argv[2]), separation=True)
    else:
        raise SystemExit("Expected unpack, split or separation")
