package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

//go:embed runtime.zip
var runtimeZip []byte

var runtimeVersion = sync.OnceValue(func() string {
	hash := sha256.Sum256(runtimeZip)
	return "runtime-" + hex.EncodeToString(hash[:12])
})

type request struct {
 OCRItems []ocrApplyItem `json:"ocr_items,omitempty"`
    OCRCrop *searchRect `json:"ocr_crop,omitempty"`
    OCRVerify *ocrVerifyRequest `json:"ocr_verify,omitempty"`
	GuideData *map[int]guidePageData `json:"blacksmith_guides,omitempty"`
	SwapPreview int `json:"swap_preview,omitempty"`
	SwapAnchor *textPoint `json:"swap_anchor,omitempty"`
	SwapRotation int `json:"swap_rotation,omitempty"`
	RedactionPlan string `json:"redaction_plan,omitempty"`
	RedactionConfirmed bool `json:"redaction_confirmed,omitempty"`
	SwapPlanID string `json:"swap_plan_id,omitempty"`
	SwapSource string `json:"swap_source,omitempty"`
	SwapPriority string `json:"swap_priority,omitempty"`
	SwapTarget string `json:"swap_target,omitempty"`
	Terms []textTerm `json:"terms,omitempty"`
 FontMark string `json:"font_mark,omitempty"`
 TermWord string `json:"term_word,omitempty"`
 TermQuery string `json:"term_query,omitempty"`
 TermOrder []int `json:"term_order,omitempty"`
 Restore string `json:"restore,omitempty"`
 Adjust *spacingPlan `json:"adjust,omitempty"`
 SwapOrder []int `json:"swap_order,omitempty"`
	FontPreviews bool `json:"font_previews,omitempty"`
	FontPicks map[string]string `json:"font_picks,omitempty"`
	FontModes map[string]saveEmbedding `json:"font_modes,omitempty"`
	FontSelection *[]string `json:"font_selection,omitempty"`
	FamilyFaces []string `json:"family_faces,omitempty"`
	FontScope string `json:"font_scope,omitempty"`
	CancelFile string `json:"cancel_file,omitempty"`
 PrintPlan json.RawMessage `json:"print_plan,omitempty"`
	SaveAsCopy bool `json:"save_as_copy,omitempty"`
 IncludeNotes *bool `json:"include_notes,omitempty"`
 ExportTarget json.RawMessage `json:"export_target,omitempty"`
 ExportSources json.RawMessage `json:"export_sources,omitempty"`
	Action          string         `json:"action"`
	Input           string         `json:"input"`
	Output          string         `json:"output,omitempty"`
	OutputDir       string         `json:"output_dir,omitempty"`
	SplitNames      []string       `json:"split_names,omitempty"`
	PDFPassword     string         `json:"pdf_password,omitempty"`
	Preset          string         `json:"preset,omitempty"`
	Profile         string         `json:"profile,omitempty"`
	CustomICC       string         `json:"custom_icc,omitempty"`
	Certificate     string         `json:"certificate,omitempty"`
	CertPassword    string         `json:"cert_password,omitempty"`
	Trust           string         `json:"trust,omitempty"`
	Gray            bool           `json:"gray,omitempty"`
	OpenResult      bool           `json:"open_result,omitempty"`
	ColorMode       string         `json:"color_mode,omitempty"`
	GrayProfile     string         `json:"gray_profile,omitempty"`
	GrayCustomICC   string         `json:"gray_custom_icc,omitempty"`
	KProfile        string         `json:"k_profile,omitempty"`
	AllowRaster     bool           `json:"allow_raster,omitempty"`
	Outline         bool           `json:"outline,omitempty"`
	Decrypt         bool           `json:"decrypt,omitempty"`
	Visible         bool           `json:"visible,omitempty"`
	Overwrite       bool           `json:"overwrite,omitempty"`
	ReplaceSource   bool           `json:"replace_source,omitempty"`
	ReplaceDocument string         `json:"replace_document,omitempty"`
	SourceSize      int64          `json:"source_size,omitempty"`
	SourceMtime     int64          `json:"source_mtime_ns,omitempty"`
	ClearSignatures bool           `json:"clear_signatures,omitempty"`
	Export          *exportOptions `json:"export,omitempty"`
	View            *viewRequest   `json:"view,omitempty"`

	MergeInputs           []mergeInput `json:"merge_inputs,omitempty"`
	InsertPages           *pageInsertion `json:"insert_pages,omitempty"`
	AllowUnencryptedMerge bool         `json:"allow_unencrypted_merge,omitempty"`
	OCRLanguage           string       `json:"ocr_language,omitempty"`
	OCRRegion             []textPoint  `json:"ocr_region,omitempty"`
	TextEdit              *textEditRequest `json:"text_edit,omitempty"`
	TextSelection         []glyphSelection `json:"text_selection,omitempty"`
	ObjectEdit            *objectEditRequest `json:"object_edit,omitempty"`
	PageLocal             bool `json:"page_local,omitempty"`
}

type printContentOptions struct {
 Forms bool `json:"forms"`
 Notes bool `json:"notes"`
}

type viewRequest struct {
	TrackWorkingTokens []int `json:"track_working_tokens,omitempty"`
	BlockedText    []int `json:"blocked_text,omitempty"`
	BlockedObjects []int `json:"blocked_objects,omitempty"`
	HiddenObjects  []int `json:"hidden_objects,omitempty"`
 PrintContent *printContentOptions `json:"print_content,omitempty"`
	Pixels       int              `json:"pixels,omitempty"`
	Page         int              `json:"page,omitempty"`
	Rotation     int              `json:"rotation,omitempty"`
	Box          string           `json:"box,omitempty"`
	Region       *screenRegion    `json:"region,omitempty"`
	DragBounds   *searchRect      `json:"drag_bounds,omitempty"`
	DragZoom     float64          `json:"drag_zoom,omitempty"`
	Pages        []int            `json:"pages,omitempty"`
	ProofProfile string           `json:"proof_profile,omitempty"`
	TACLimit     *float64         `json:"tac_limit,omitempty"`
	HidePlates   []string         `json:"hide_plates,omitempty"`
	ProofDisplay string `json:"proof_display,omitempty"`
	Order        []int            `json:"order,omitempty"`
	Rotations    []int            `json:"rotations,omitempty"`
	Bookmarks    []bookmarkChange `json:"bookmarks,omitempty"`
}

type plateInfo struct {
	Name     string  `json:"name"`
	PreviewCMYK []int `json:"preview_cmyk,omitempty"`
	Active   bool    `json:"active"`
	Coverage float64 `json:"coverage"`
	Maximum  float64 `json:"maximum"`
	Pages    []int   `json:"pages"`
}

type viewResponse struct {
    OCRCrop *ocrDetailCrop `json:"ocr_crop,omitempty"`
    OCRCheck *ocrCheckResult `json:"ocr_check,omitempty"`
    OCRPage *searchPage `json:"ocr_page"`
	GuideData *map[int]guidePageData `json:"blacksmith_guides,omitempty"`
	Redaction *redactionReport `json:"redaction,omitempty"`
	TermPages []searchPage `json:"term_pages"`
	Terms []textTerm `json:"terms"`
 Backup string `json:"backup"`
 FaceName string `json:"face_name"`
 Swap *fontSwapReport `json:"swap,omitempty"`
	DocumentFonts []catalogFace `json:"document_fonts,omitempty"`
	FontPlan *subsetPlan `json:"font_plan,omitempty"`
	FontInventory *saveFontReport `json:"font_inventory,omitempty"`
	PrintPlanVersion json.RawMessage `json:"print_plan_version,omitempty"`
	SaveAsCheck string `json:"save_as_check,omitempty"`
	WorkingRemap map[int]int `json:"working_remap,omitempty"`
	WrittenTextBlock int `json:"written_text_block,omitempty"`
	MovedSelection *movedCanvasSelection `json:"moved_selection,omitempty"`
	ExportTarget json.RawMessage `json:"export_target,omitempty"`
 ExportSources json.RawMessage `json:"export_sources,omitempty"`
	Inventory    *pageInventory         `json:"inventory,omitempty"`
	TextPage     *textPage              `json:"text_page,omitempty"`
	ObjectPage   *objectPage            `json:"object_page,omitempty"`
	ObjectClipboard []byte              `json:"object_clipboard,omitempty"`
	Sizes        []map[string][2]float64 `json:"sizes"`
	PageGeometry json.RawMessage `json:"page_geometry,omitempty"`
 ChangedPageGeometry json.RawMessage `json:"changed_page_geometry"`
	Pages        int                     `json:"pages"`
	ChangedPages []int                  `json:"changed_pages,omitempty"`
	OrderMemberToken int                `json:"order_member_token,omitempty"`
	OrderMemberTokens []int            `json:"order_member_tokens,omitempty"`
	MemberGroupPath string              `json:"member_group_path,omitempty"`
	DPI          int                     `json:"dpi"`
	MaximumTAC   *float64                `json:"maximum_tac,omitempty"`
	TACCheck     *proofTACCheck          `json:"tac_check,omitempty"`
	PlateTones   *proofToneRaster         `json:"plate_tones,omitempty"`
	OutputIntent string                  `json:"output_intent"`
	Simulation   string                  `json:"simulation"`
	Image        []byte                  `json:"image"`
	RasterWidth  int                     `json:"raster_width"`
	RasterHeight int                     `json:"raster_height"`
	RasterScale  float64                 `json:"raster_scale"`
	DragBounds   searchRect              `json:"drag_bounds,omitempty"`
	Plates       []plateInfo             `json:"plates"`
	UsedPlates   []plateInfo             `json:"used_plates"`
	MergeInfo    []mergeSourceInfo       `json:"merge_info"`
	SplitNamesText string                `json:"split_names_text,omitempty"`
	SplitNamesLiteral bool               `json:"split_names_literal,omitempty"`
	InsertColor  *insertionColors        `json:"insert_color,omitempty"`
	Bookmarks    []pdfBookmark           `json:"bookmarks"`
}

type response struct {
	Collision *termCollision `json:"collision,omitempty"`
	Status  string        `json:"status"`
	Message string        `json:"message"`
	View    *viewResponse `json:"view"`
}

func operationError(message string) response {
	return response{Status: "error", Message: message}
}

func appRuntime() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	root := filepath.Join(cache, storageName)
	target := filepath.Join(root, runtimeVersion())
	if runtimeReady(target) {
		return target, nil
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(root, "rozbalovani-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	if err := unpackRuntime(stage); err != nil {
		return "", err
	}
	if packagedPrintPDF() && !printPDFModulesReady(stage) {
		return "", errors.New("Chybí součásti pro tisk do PDF.")
	}
	if err := os.WriteFile(filepath.Join(stage, "ready"), nil, 0600); err != nil {
		return "", err
	}
	if err := os.Rename(stage, target); err != nil && !runtimeReady(target) {
		return "", err
	}
	return target, nil
}

// Preview-only packages predate C5. Once the bundle ships either print
// module, both must be present in the extracted runtime, even on cache hits.
var printPDFModules = [...]string{"print_pdf_plan.py", "print_pdf_stage.py"}

var packagedPrintPDF = sync.OnceValue(func() bool {
	files, err := zip.NewReader(bytes.NewReader(runtimeZip), int64(len(runtimeZip)))
	if err == nil {
		for _, file := range files.File {
			if file.Name == printPDFModules[0] || file.Name == printPDFModules[1] {
				return true
			}
		}
	}
	return false
})

func printPDFModulesReady(path string) bool {
	for _, name := range printPDFModules {
		info, err := os.Stat(filepath.Join(path, name))
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return false
		}
	}
	return true
}

func runtimeReady(path string) bool {
	for _, name := range []string{"ready", "python.exe", "engine.py", "document_fonts.py", "save_font_subset.py", "save_font_plan.py", "save_font_inventory.py", "bookmarks.py", "reader_search.py", "ocr.py", "text_edit.py", "text_block.py", "block_fonts.py", "system_fonts.py", "color_conversion.py", "export_settings.py", "export_presets.json", "export_target_guard.py", "export_target_protocol.py", "export_target_probe.py", "export_copy_stage.py", "export_inventory.py", "export_preflight.py", "export_note_filter.py", "export_print_stage.py", "export_rgb_stage.py", "pdfx.py",
		filepath.Join("text-fonts", "LiberationSans-Regular.ttf"),
		filepath.Join("packages", "fontTools", "ttLib", "__init__.py"),
		filepath.Join("tessdata", "ces.traineddata"), filepath.Join("tessdata", "eng.traineddata"),
		"proof.py", "reader_render.py", "reader_drag.py", "print_profiles.py", "profiles.json", filepath.Join("ghostscript", "bin", "gswin64c.exe"),
		filepath.Join("ghostscript", "bin", "gsdll64.dll")} {
		info, err := os.Stat(filepath.Join(path, name))
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
	}
	return !packagedPrintPDF() || printPDFModulesReady(path)
}

func unpackRuntime(stage string) error {
	files, err := zip.NewReader(bytes.NewReader(runtimeZip), int64(len(runtimeZip)))
	if err != nil {
		return err
	}
	for _, entry := range files.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		name := filepath.FromSlash(entry.Name)
		if !filepath.IsLocal(name) {
			return errors.New("neplatná cesta ve vestavěném archivu")
		}
		destination := filepath.Join(stage, name)
		if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
			return err
		}
		if err := extractEntry(entry, destination); err != nil {
			return err
		}
	}
	return nil
}

func extractEntry(entry *zip.File, destination string) error {
	src, err := entry.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := io.Copy(dst, src)
	return errors.Join(writeErr, dst.Close())
}

func engineCommand(args ...string) (*exec.Cmd, error) {
	return engineCommandContext(context.Background(), args...)
}

func engineCommandContext(ctx context.Context, args ...string) (*exec.Cmd, error) {
	dir, err := appRuntime()
	if err != nil {
		return nil, fmt.Errorf("Součásti aplikace se nepodařilo rozbalit.\n%w", err)
	}
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "python.exe"),
		append([]string{"-B", "-I", "-X", "utf8", filepath.Join(dir, "engine.py")}, args...)...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd, nil
}

func runOperation(req request) response {
	return runOperationContext(context.Background(), req)
}

func runOperationContext(ctx context.Context, req request) response {
	return runOperationWithProgress(ctx, req, nil)
}

// The Windows integration suite supplies the unpacked engine command.
var newOperationCommand = engineCommandContext

func runOperationWithProgress(ctx context.Context, req request, report func(exportProgressEvent)) response {
	var args []string
	if report != nil {
		args = append(args, "--export-progress")
	}
	cmd, err := newOperationCommand(ctx, args...)
	if err != nil {
		return operationError(err.Error())
	}
	return executeEngineOperation(ctx, cmd, req, report)
}

func executeEngineOperation(ctx context.Context, cmd *exec.Cmd, req request, report func(exportProgressEvent)) response {
	payload, err := json.Marshal(req)
	if err != nil {
		return operationError(err.Error())
	}
	cmd.Stdin = bytes.NewReader(payload)
	var progress *exportProgressWriter
	if report != nil {
		progress = &exportProgressWriter{report: report}
		cmd.Stderr = progress
	}
	output, err := cmd.Output()
	if ctx.Err() == context.Canceled {
		return operationError("Úprava textu byla přerušena. Rozpracovaný text zůstal v otevřené kartě.")
	}
	if ctx.Err() == context.DeadlineExceeded {
		return operationError("Úprava textu trvala příliš dlouho. Rozpracovaný text zůstal v otevřené kartě.")
	}
	if err != nil {
		if progress == nil {
			return operationError(fmt.Sprintf("Zpracování PDF se nepodařilo spustit.\n%v", err))
		}
		message := fmt.Sprintf("Zpracování PDF skončilo chybou.\n%v", err)
		if !progress.overflow && !bytes.HasPrefix(progress.line, []byte(exportProgressPrefix)) {
			progress.diagnostics = append(progress.diagnostics, progress.line...)
		}
		if diagnostic := strings.TrimSpace(string(progress.diagnostics)); diagnostic != "" {
			message += "\n" + diagnostic
		}
		return operationError(message)
	}
	var result response
	if err := json.Unmarshal(output, &result); err != nil {
		return operationError("Komunikace se zpracováním PDF se nezdařila.")
	}
	return result
}
