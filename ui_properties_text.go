package main

const (
	uiMergeSourcePageCount          uiMessage = "win32.properties.MergeSourcePageCount"
	uiReadPageCountFirst            uiMessage = "win32.properties.ReadPageCountFirst"
	uiTargetPositionError           uiMessage = "win32.properties.TargetPositionError"
	uiSearchStopped                 uiMessage = "win32.properties.SearchStopped"
	uiSearchingDocument             uiMessage = "win32.properties.SearchingDocument"
	uiSearchProgress                uiMessage = "win32.properties.SearchProgress"
	uiSearchCount                   uiMessage = "win32.properties.SearchCount"
	uiSearchLimit                   uiMessage = "win32.properties.SearchLimit"
	uiNoSearchMatch                 uiMessage = "win32.properties.NoSearchMatch"
	uiOutputIntentUnspecified       uiMessage = "win32.properties.OutputIntentUnspecified"
	uiDocumentInfo                  uiMessage = "win32.properties.DocumentInfo"
	uiProofInfo                     uiMessage = "win32.properties.ProofInfo"
	uiPageSample                    uiMessage = "win32.properties.PageSample"
	uiProofMaximumTAC               uiMessage = "win32.properties.ProofMaximumTAC"
	uiProofCursorHint               uiMessage = "win32.properties.ProofCursorHint"
	uiProofCursorPage               uiMessage = "win32.properties.ProofCursorPage"
	uiProofCursorLast               uiMessage = "win32.properties.ProofCursorLast"
	uiProofTACLimit                 uiMessage = "win32.properties.ProofTACLimit"
	uiProofTACLimitHelp             uiMessage = "win32.properties.ProofTACLimitHelp"
	uiProofTACInvalid               uiMessage = "win32.properties.ProofTACInvalid"
	uiProofTACDisabled              uiMessage = "win32.properties.ProofTACDisabled"
	uiProofTACUnavailable           uiMessage = "win32.properties.ProofTACUnavailable"
	uiProofTACExceeded              uiMessage = "win32.properties.ProofTACExceeded"
	uiProofTACWithin                uiMessage = "win32.properties.ProofTACWithin"
	uiProofTACScanExceeded          uiMessage = "win32.properties.ProofTACScanExceeded"
	uiProofTACScanWithin            uiMessage = "win32.properties.ProofTACScanWithin"
	uiProofTACScanPage              uiMessage = "win32.properties.ProofTACScanPage"
	uiPageTotal                     uiMessage = "win32.properties.PageTotal"
	uiNoEditableObject              uiMessage = "win32.properties.NoEditableObject"
	uiVectorShape                   uiMessage = "win32.properties.VectorShape"
	uiSelectedImage                 uiMessage = "win32.properties.SelectedImage"
	uiSelectedWidget                uiMessage = "win32.properties.SelectedWidget"
	uiPDFGroup                      uiMessage = "win32.properties.PDFGroup"
	uiSelectedObjects               uiMessage = "win32.properties.SelectedObjects"
	uiMixedCanvasSelection          uiMessage = "win32.properties.MixedCanvasSelection"
	uiCanvasRegionUnavailable       uiMessage = "win32.properties.CanvasRegionUnavailable"
	uiObjectsUnavailable            uiMessage = "win32.properties.ObjectsUnavailable"
	uiLayers                        uiMessage = "win32.layers.rail"
	uiLayersAndObjects              uiMessage = "win32.layers.heading"
	uiLayerTreeHelp                 uiMessage = "win32.layers.tree.help"
	uiLayerReading                  uiMessage = "win32.layers.loading"
	uiLayerReadError                uiMessage = "win32.layers.read_error"
	uiLayerPage                     uiMessage = "win32.layers.page"
	uiLayerPageLimited              uiMessage = "win32.layers.page_limited"
	uiPDFLayers                     uiMessage = "win32.layers.pdf_groups"
	uiLayerStateUnknown             uiMessage = "win32.layers.state_unspecified"
	uiLayerStateOn                  uiMessage = "win32.layers.state_on"
	uiLayerStateOff                 uiMessage = "win32.layers.state_off"
	uiLayerLocked                   uiMessage = "win32.layers.locked"
	uiLayerContents                 uiMessage = "win32.layers.page_contents"
	uiLayerEmpty                    uiMessage = "win32.layers.empty_page"
	uiLayerImage                    uiMessage = "win32.layers.image"
	uiLayerTransparencyGroup        uiMessage = "win32.layers.transparency_group"
	uiLayerObjectGroup              uiMessage = "win32.layers.object_group"
	uiLayerHiddenText               uiMessage = "win32.layers.invisible_text"
	uiLayerWidget                   uiMessage = "win32.layers.widget"
	uiLayerShading                  uiMessage = "win32.layers.shading"
	uiLayerItemUnavailable          uiMessage = "win32.layers.item_unavailable"
	uiWorkingHideItem               uiMessage = "win32.layers.work.hide"
	uiWorkingShowItem               uiMessage = "win32.layers.work.show"
	uiWorkingLockItem               uiMessage = "win32.layers.work.lock"
	uiWorkingUnlockItem             uiMessage = "win32.layers.work.unlock"
	uiWorkingLocked                 uiMessage = "win32.layers.work.locked"
	uiWorkingHidden                 uiMessage = "win32.layers.work.hidden"
	uiPresetManualName              uiMessage = "win32.export.preset.manual.name"
	uiPresetManualDescription       uiMessage = "win32.export.preset.manual.description"
	uiPresetPrintName               uiMessage = "win32.export.preset.print.name"
	uiPresetPrintDescription        uiMessage = "win32.export.preset.print.description"
	uiPresetPressName               uiMessage = "win32.export.preset.press.name"
	uiPresetPressDescription        uiMessage = "win32.export.preset.press.description"
	uiPresetDigitalSmallName        uiMessage = "win32.export.preset.digital-small.name"
	uiPresetDigitalSmallDescription uiMessage = "win32.export.preset.digital-small.description"
	uiPresetDigitalHighName         uiMessage = "win32.export.preset.digital-high.name"
	uiPresetDigitalHighDescription  uiMessage = "win32.export.preset.digital-high.description"
	uiPresetExportName              uiMessage = "win32.export.preset.export.name"
	uiPresetExportDescription       uiMessage = "win32.export.preset.export.description"
	uiPresetFlattenName             uiMessage = "win32.export.preset.flatten.name"
	uiPresetFlattenDescription      uiMessage = "win32.export.preset.flatten.description"
	uiPresetPdfx1AName              uiMessage = "win32.export.preset.pdfx-1a.name"
	uiPresetPdfx1ADescription       uiMessage = "win32.export.preset.pdfx-1a.description"
	uiPresetPdfx3Name               uiMessage = "win32.export.preset.pdfx-3.name"
	uiPresetPdfx3Description        uiMessage = "win32.export.preset.pdfx-3.description"
	uiPresetPdfx4Name               uiMessage = "win32.export.preset.pdfx-4.name"
	uiPresetPdfx4Description        uiMessage = "win32.export.preset.pdfx-4.description"
	uiCollapseSection               uiMessage = "win32.properties.CollapseSection"
	uiExpandSection                 uiMessage = "win32.properties.ExpandSection"
	uiViewMode                      uiMessage = "win32.properties.ViewMode"
	uiViewModeHelp                  uiMessage = "win32.properties.ViewModeHelp"
	uiLayoutAids                    uiMessage = "ui.pomucky.rozvrzeni.6ad91743f5"
	uiLayoutGrid                    uiMessage = "ui.mrizka.862e4fe064"
	uiShowLayoutGrid                uiMessage = "ui.zobrazit.mrizku.8cfde93724"
	uiLayoutGridHelp                uiMessage = "win32.properties.LayoutGridHelp"
	uiDocumentPassword              uiMessage = "win32.properties.DocumentPassword"
	uiDocumentPasswordHelp          uiMessage = "win32.properties.DocumentPasswordHelp"
	uiViewFullscreen                uiMessage = "win32.properties.ViewFullscreen"
	uiFlowContinuous                uiMessage = "win32.properties.FlowContinuous"
	uiScreenBox                     uiMessage = "win32.properties.ScreenBox"
	uiCropBox                       uiMessage = "win32.properties.CropBox"
	uiMediaBox                      uiMessage = "win32.properties.MediaBox"
	uiTrimBox                       uiMessage = "win32.properties.TrimBox"
	uiBleedBox                      uiMessage = "win32.properties.BleedBox"
	uiReloadPassword                uiMessage = "win32.properties.ReloadPassword"
	uiSaveExport                    uiMessage = "win32.properties.SaveExport"
	uiExportPreset                  uiMessage = "win32.properties.ExportPreset"
	uiExportPresetHelp              uiMessage = "win32.properties.ExportPresetHelp"
	uiExportPages                   uiMessage = "win32.properties.ExportPages"
	uiExportPagesHelp               uiMessage = "win32.properties.ExportPagesHelp"
	uiAllPages                      uiMessage = "ui.vsechny.strany.8e2330fc34"
	uiCurrentPage                   uiMessage = "ui.aktualni.strana.e5bc8052eb"
	uiCustomRange                   uiMessage = "win32.properties.CustomRange"
	uiSelectedThumbnails            uiMessage = "ui.vybrane.nahledy.e8b71a8bf7"
	uiRangeExample                  uiMessage = "win32.properties.RangeExample"
	uiOutputColor                   uiMessage = "win32.properties.OutputColor"
	uiOutputColorHelp               uiMessage = "win32.properties.OutputColorHelp"
	uiKeepColors                    uiMessage = "win32.properties.KeepColors"
	uiGrayDevice                    uiMessage = "win32.properties.GrayDevice"
	uiRichBlackK                    uiMessage = "win32.properties.RichBlackK"
	uiExplicitCMYK                  uiMessage = "win32.properties.ExplicitCMYK"
	uiCustomOutputICC               uiMessage = "win32.properties.CustomOutputICC"
	uiBrowseICC                     uiMessage = "win32.properties.BrowseICC"
	uiGrayConversionICC             uiMessage = "win32.properties.GrayConversionICC"
	uiGrayProofICC                  uiMessage = "win32.properties.GrayProofICC"
	uiAutomaticFromDocument         uiMessage = "win32.properties.AutomaticFromDocument"
	uiGrayGamma22                   uiMessage = "win32.properties.GrayGamma22"
	uiGrayGamma18                   uiMessage = "win32.properties.GrayGamma18"
	uiCustomGrayICC                 uiMessage = "win32.properties.CustomGrayICC"
	uiKOutputProfile                uiMessage = "win32.properties.KOutputProfile"
	uiConvertTextOutlines           uiMessage = "win32.properties.ConvertTextOutlines"
	uiRemovePasswordRestrictions    uiMessage = "win32.properties.RemovePasswordRestrictions"
	uiAllowKRaster                  uiMessage = "win32.properties.AllowKRaster"
	uiExportParameters              uiMessage = "win32.properties.ExportParameters"
	uiExportParametersHelp          uiMessage = "win32.properties.ExportParametersHelp"
	uiRenderingIntent               uiMessage = "win32.properties.RenderingIntent"
	uiBlackPoint                    uiMessage = "win32.properties.BlackPoint"
	uiImages                        uiMessage = "win32.properties.Images"
	uiCompression                   uiMessage = "win32.properties.Compression"
	uiPlateCheck                    uiMessage = "win32.properties.PlateCheck"
	uiKRepair                       uiMessage = "win32.properties.KRepair"
	uiFromPDF                       uiMessage = "win32.properties.FromPDF"
	uiPerceptual                    uiMessage = "win32.properties.Perceptual"
	uiRelative                      uiMessage = "win32.properties.Relative"
	uiSaturation                    uiMessage = "win32.properties.Saturation"
	uiAbsolute                      uiMessage = "win32.properties.Absolute"
	uiAutomatic                     uiMessage = "win32.properties.Automatic"
	uiTurnOn                        uiMessage = "win32.properties.TurnOn"
	uiTurnOff                       uiMessage = "win32.properties.TurnOff"
	uiUnchanged                     uiMessage = "win32.properties.Unchanged"
	uiResolution75                  uiMessage = "win32.properties.Resolution75"
	uiResolution150                 uiMessage = "win32.properties.Resolution150"
	uiResolution300                 uiMessage = "win32.properties.Resolution300"
	uiResolution600                 uiMessage = "win32.properties.Resolution600"
	uiAutomaticCompression          uiMessage = "win32.properties.AutomaticCompression"
	uiLossless                      uiMessage = "win32.properties.Lossless"
	uiResetExport                   uiMessage = "win32.properties.ResetExport"
	uiSignDocument                  uiMessage = "ui.podepsat.dokument.bb07a5d6ed"
	uiSignDocumentHelp              uiMessage = "win32.properties.SignDocumentHelp"
	uiPKCSFile                      uiMessage = "win32.properties.PKCSFile"
	uiPropertyNoShortcut            uiMessage = "win32.properties.shortcut.NoShortcut"
	uiPropertyTab                   uiMessage = "win32.properties.shortcut.Tab"
	uiPropertyCloseTab              uiMessage = "win32.properties.shortcut.CloseTab"
	uiPropertySwitchTab             uiMessage = "win32.properties.shortcut.SwitchTab"
	uiPropertySearchResults         uiMessage = "win32.properties.shortcut.SearchResults"
	uiPropertyZoom                  uiMessage = "win32.properties.shortcut.Zoom"
	uiPropertyFullscreen            uiMessage = "win32.properties.shortcut.Fullscreen"
	uiPropertyPageOrder             uiMessage = "win32.properties.shortcut.PageOrder"
	uiPropertyScroll                uiMessage = "win32.properties.shortcut.Scroll"
	uiPropertyPageEnds              uiMessage = "win32.properties.shortcut.PageEnds"
	uiPropertySearchEnter           uiMessage = "win32.properties.shortcut.SearchEnter"
	uiPropertyApplyText             uiMessage = "win32.properties.shortcut.ApplyText"
	uiPropertyPointSelect           uiMessage = "win32.properties.shortcut.PointSelect"
	uiPropertyRectSelect            uiMessage = "win32.properties.shortcut.RectSelect"
	uiPropertyLasso                 uiMessage = "win32.properties.shortcut.Lasso"
	uiPropertyFinishLasso           uiMessage = "win32.properties.shortcut.FinishLasso"
	uiPropertySelectModifiers       uiMessage = "win32.properties.shortcut.SelectModifiers"
	uiPropertyAltDrag               uiMessage = "win32.properties.shortcut.AltDrag"
	uiPropertySkewDrag              uiMessage = "win32.properties.shortcut.SkewDrag"
	uiPropertyDuplicate             uiMessage = "win32.properties.shortcut.Duplicate"
	uiPropertyCropWheel             uiMessage = "win32.properties.shortcut.CropWheel"
	uiPropertySelectPages           uiMessage = "win32.properties.shortcut.SelectPages"
	uiPropertyDeletePages           uiMessage = "win32.properties.shortcut.DeletePages"
	uiChoose                        uiMessage = "win32.properties.Choose"
	uiCertificatePassword           uiMessage = "win32.properties.CertificatePassword"
	uiVisibleSignature              uiMessage = "win32.properties.VisibleSignature"
	uiSaveSignedPDF                 uiMessage = "win32.properties.SaveSignedPDF"
	uiVerifySignatures              uiMessage = "ui.overit.podpisy.23bad6f728"
	uiVerifySignatureHelp           uiMessage = "win32.properties.VerifySignatureHelp"
	uiExtraRootCertificate          uiMessage = "win32.properties.ExtraRootCertificate"
	uiProofProfile                  uiMessage = "win32.properties.ProofProfile"
	uiProofProfileHelp              uiMessage = "win32.properties.ProofProfileHelp"
	uiDefaultCMYK                   uiMessage = "win32.properties.DefaultCMYK"
	uiPrintArea                     uiMessage = "win32.properties.PrintArea"
	uiPagePlates                    uiMessage = "win32.properties.PagePlates"
	uiPagePlatesHelp                uiMessage = "win32.properties.PagePlatesHelp"
	uiAllPlates                     uiMessage = "ui.vsechny.desky.2e69c02aa7"
	uiDisablePlates                 uiMessage = "win32.properties.DisablePlates"
	uiCheckDocument                 uiMessage = "win32.properties.CheckDocument"
	uiCheckSelected                 uiMessage = "win32.properties.CheckSelected"
	uiConvertDocumentColors         uiMessage = "win32.properties.ConvertDocumentColors"
	uiConvertDocumentColorsHelp     uiMessage = "win32.properties.ConvertDocumentColorsHelp"
	uiBlackOnlyCMYK                 uiMessage = "win32.properties.BlackOnlyCMYK"
	uiTargetCMYK                    uiMessage = "win32.properties.TargetCMYK"
	uiConvertAndOpen                uiMessage = "win32.properties.ConvertAndOpen"
	uiOCRPages                      uiMessage = "win32.properties.OCRPages"
	uiOCRPagesHelp                  uiMessage = "win32.properties.OCRPagesHelp"
	uiRecognitionLanguage           uiMessage = "ui.jazyk.rozpoznavani.bd28cb10ed"
	uiRecognitionLanguageHelp       uiMessage = "win32.properties.RecognitionLanguageHelp"
	uiCzechEnglish                  uiMessage = "ui.cestina.anglictina.047e63b32a"
	uiCzechLanguage                 uiMessage = "ui.cestina.f09dc57494"
	uiEnglishLanguage               uiMessage = "ui.anglictina.e1b2b02e38"
	uiRecognizeText                 uiMessage = "ui.rozpoznat.text.48f1a7abf7"
	uiUndoOCR                       uiMessage = "win32.properties.UndoOCR"
	uiMergeSources                  uiMessage = "win32.properties.MergeSources"
	uiMergeSourcesHelp              uiMessage = "win32.properties.MergeSourcesHelp"
	uiAddFiles                      uiMessage = "win32.properties.AddFiles"
	uiAddOpenPDF                    uiMessage = "win32.properties.AddOpenPDF"
	uiAddSelectedPages              uiMessage = "win32.properties.AddSelectedPages"
	uiFilesToMerge                  uiMessage = "win32.properties.FilesToMerge"
	uiMoveUp                        uiMessage = "win32.properties.MoveUp"
	uiMoveDown                      uiMessage = "win32.properties.MoveDown"
	uiRemove                        uiMessage = "win32.properties.Remove"
	uiPagesToAdd                    uiMessage = "win32.properties.PagesToAdd"
	uiMergeRangeExample             uiMessage = "win32.properties.MergeRangeExample"
	uiMergeInputPassword            uiMessage = "win32.properties.MergeInputPassword"
	uiInspectPageCount              uiMessage = "win32.properties.InspectPageCount"
	uiMergeOutput                   uiMessage = "win32.properties.MergeOutput"
	uiMergeOutputHelp               uiMessage = "win32.properties.MergeOutputHelp"
	uiSaveMerged                    uiMessage = "win32.properties.SaveMerged"
	uiFinishEditBeforePageMove      uiMessage = "win32.properties.FinishEditBeforePageMove"
	uiConfirmPageMove               uiMessage = "win32.properties.ConfirmPageMove"
	uiPageMoveUnchanged             uiMessage = "win32.properties.PageMoveUnchanged"
	uiMovePages                     uiMessage = "win32.properties.MovePages"
	uiMovePagesHelp                 uiMessage = "win32.properties.MovePagesHelp"
	uiTargetPosition                uiMessage = "win32.properties.TargetPosition"
	uiTargetPositionRange           uiMessage = "win32.properties.TargetPositionRange"
	uiMove                          uiMessage = "win32.properties.Move"
	uiMoveBefore                    uiMessage = "win32.properties.MoveBefore"
	uiMoveAfter                     uiMessage = "win32.properties.MoveAfter"
	uiRotateAndDelete               uiMessage = "win32.properties.RotateAndDelete"
	uiRotateAndDeleteHelp           uiMessage = "win32.properties.RotateAndDeleteHelp"
	uiRotateLeft                    uiMessage = "ui.otocit.vlevo.0ee9474c45"
	uiRotateRight                   uiMessage = "ui.otocit.vpravo.2a1784a847"
	uiDeleteSelection               uiMessage = "win32.properties.DeleteSelection"
	uiUndoChange                    uiMessage = "win32.properties.UndoChange"
	uiSaveEditedCopy                uiMessage = "win32.properties.SaveEditedCopy"
	uiDocumentText                  uiMessage = "win32.properties.DocumentText"
	uiDocumentTextHelp              uiMessage = "win32.properties.DocumentTextHelp"
	uiSearch                        uiMessage = "win32.properties.Search"
	uiClear                         uiMessage = "win32.properties.Clear"
	uiPreviousMatch                 uiMessage = "win32.properties.PreviousMatch"
	uiNextMatch                     uiMessage = "win32.properties.NextMatch"
	uiSearchResults                 uiMessage = "win32.properties.SearchResults"
	uiObjectSelection               uiMessage = "ui.vyber.objektu.bde41a0443"
	uiObjectSelectionHelp           uiMessage = "win32.properties.ObjectSelectionHelp"
	uiSelectByClick                 uiMessage = "win32.properties.SelectByClick"
	uiRectangleSelection            uiMessage = "win32.properties.RectangleSelection"
	uiPolygonLassoKey               uiMessage = "win32.properties.PolygonLassoKey"
	uiSelectPageObject              uiMessage = "win32.properties.SelectPageObject"
	uiObjectActions                 uiMessage = "win32.properties.ObjectActions"
	uiObjectActionsHelp             uiMessage = "win32.properties.ObjectActionsHelp"
	uiGroupObjects                  uiMessage = "win32.properties.GroupObjects"
	uiGroupObjectsHelp              uiMessage = "win32.properties.GroupObjectsHelp"
	uiObjectOrderBoundary           uiMessage = "win32.properties.ObjectOrderBoundary"
	uiObjectToBackHelp              uiMessage = "win32.properties.ObjectToBackHelp"
	uiObjectToFrontHelp             uiMessage = "win32.properties.ObjectToFrontHelp"
	uiObjectToBack                  uiMessage = "win32.properties.ObjectToBack"
	uiObjectToFront                 uiMessage = "win32.properties.ObjectToFront"
	uiUngroupObjectsHelp            uiMessage = "win32.properties.UngroupObjectsHelp"
	uiRenameObjectGroup             uiMessage = "win32.properties.RenameObjectGroup"
	uiRenameObjectGroupHint         uiMessage = "win32.properties.RenameObjectGroupHint"
	uiInsertIntoGroupAbove          uiMessage = "win32.properties.InsertIntoGroupAbove"
	uiInsertIntoGroupBelow          uiMessage = "win32.properties.InsertIntoGroupBelow"
	uiExtractGroupMember            uiMessage = "win32.properties.ExtractGroupMember"
	uiDeleteObjectGroup             uiMessage = "win32.properties.DeleteObjectGroup"
	uiUngroupObjects                uiMessage = "win32.properties.UngroupObjects"
	uiObjectOrderFront              uiMessage = "win32.properties.ObjectOrderFront"
	uiObjectOrderBack               uiMessage = "win32.properties.ObjectOrderBack"
	uiObjectOrderFrontHelp          uiMessage = "win32.properties.ObjectOrderFrontHelp"
	uiObjectOrderBackHelp           uiMessage = "win32.properties.ObjectOrderBackHelp"
	uiFlipObjectHorizontal          uiMessage = "win32.properties.FlipObjectHorizontal"
	uiFlipObjectVertical            uiMessage = "win32.properties.FlipObjectVertical"
	uiFlipObjectHorizontalHelp      uiMessage = "win32.properties.FlipObjectHorizontalHelp"
	uiFlipObjectVerticalHelp        uiMessage = "win32.properties.FlipObjectVerticalHelp"
	uiCropImage                     uiMessage = "win32.properties.CropImage"
	uiConfirmImageCrop              uiMessage = "win32.properties.ConfirmImageCrop"
	uiCancelImageCrop               uiMessage = "win32.properties.CancelImageCrop"
	uiCropImageHint                 uiMessage = "win32.properties.CropImageHint"
	uiEditImageCropHint             uiMessage = "win32.properties.EditImageCropHint"
	uiCropMovePair                  uiMessage = "win32.properties.CropMovePair"
	uiCropMoveMask                  uiMessage = "win32.properties.CropMoveMask"
	uiCropMoveImage                 uiMessage = "win32.properties.CropMoveImage"
	uiCropMoveHelp                  uiMessage = "win32.properties.CropMoveHelp"
	uiCropImageScale                uiMessage = "win32.properties.CropImageScale"
	uiCropZoomOut                   uiMessage = "win32.properties.CropZoomOut"
	uiCropZoomIn                    uiMessage = "win32.properties.CropZoomIn"
	uiCropMoveImageHint             uiMessage = "win32.properties.CropMoveImageHint"
	uiResetImageCrop                uiMessage = "win32.properties.ResetImageCrop"
	uiChooseImageCrop               uiMessage = "win32.properties.ChooseImageCrop"
	uiCropAspectRatio               uiMessage = "win32.properties.CropAspectRatio"
	uiCropFreeRatio                 uiMessage = "win32.properties.CropFreeRatio"
	uiCropSquareRatio               uiMessage = "win32.properties.CropSquareRatio"
	uiCropRectangle                 uiMessage = "ui.obdelnik.e80dea7331"
	uiCropSquare                    uiMessage = "ui.ctverec.410ecb62ac"
	uiCropOval                      uiMessage = "ui.oval.f6f90ef7db"
	uiCropCircle                    uiMessage = "ui.kruh.74b14ff22d"
	uiObjectCopyKey                 uiMessage = "win32.properties.ObjectCopyKey"
	uiObjectPasteKey                uiMessage = "win32.properties.ObjectPasteKey"
	uiObjectDuplicateKey            uiMessage = "win32.properties.ObjectDuplicateKey"
	uiObjectRemoveKey               uiMessage = "win32.properties.ObjectRemoveKey"
	uiObjectUndoKey                 uiMessage = "win32.properties.ObjectUndoKey"
	uiRecentFiles                   uiMessage = "win32.properties.RecentFiles"
	uiShowMore                      uiMessage = "win32.properties.ShowMore"
	uiShowFewer                     uiMessage = "win32.properties.ShowFewer"
	uiNoRecentPDFs                  uiMessage = "win32.properties.NoRecentPDFs"
	uiRecentPDFList                 uiMessage = "win32.properties.RecentPDFList"
	uiSplitSeparate                 uiMessage = "win32.properties.SplitSeparate"
	uiSplitCombined                 uiMessage = "win32.properties.SplitCombined"
	uiSplitSaveOne                  uiMessage = "win32.properties.SplitSaveOne"
	uiSplitCombinedHelp             uiMessage = "win32.properties.SplitCombinedHelp"
	uiSplitPages                    uiMessage = "win32.properties.SplitPages"
	uiSplitPagesHelp                uiMessage = "win32.properties.SplitPagesHelp"
	uiSplitNames                    uiMessage = "win32.properties.SplitNames"
	uiSplitNamesHelp                uiMessage = "win32.properties.SplitNamesHelp"
	uiSplitSeparator                uiMessage = "win32.properties.SplitSeparator"
	uiSplitSeparatorExample         uiMessage = "win32.properties.SplitSeparatorExample"
	uiSplitImport                   uiMessage = "win32.properties.SplitImport"
	uiSplitImportHelp               uiMessage = "win32.properties.SplitImportHelp"
	uiSplitImportFiles              uiMessage = "win32.properties.SplitImportFiles"
	uiSplitImportDone               uiMessage = "win32.properties.SplitImportDone"
	uiSplitNamesCount               uiMessage = "win32.properties.SplitNamesCount"
	uiSplitNamesEmptyEntry          uiMessage = "win32.properties.SplitNamesEmptyEntry"
	uiSplitToFolder                 uiMessage = "win32.properties.SplitToFolder"
	uiSplitFolderTitle              uiMessage = "win32.properties.SplitFolderTitle"
	uiSplitFolderUnavailable        uiMessage = "win32.properties.SplitFolderUnavailable"
	uiTextSelection                 uiMessage = "win32.properties.TextSelection"
	uiTextCursorSelection           uiMessage = "win32.properties.TextCursorSelection"
	uiTextRectangleSelection        uiMessage = "win32.properties.TextRectangleSelection"
	uiTextLassoSelection            uiMessage = "win32.properties.TextLassoSelection"
	uiTextParagraphFrame            uiMessage = "win32.properties.TextParagraphFrame"
	uiNewTextFrameHint              uiMessage = "win32.properties.NewTextFrameHint"
	uiNewPointTextHint              uiMessage = "win32.properties.NewPointTextHint"
	uiTextSelectionInstructions     uiMessage = "win32.properties.TextSelectionInstructions"
	uiHideSelectionHelp             uiMessage = "win32.properties.HideSelectionHelp"
	uiTextSelectionHelp             uiMessage = "win32.properties.TextSelectionHelp"
	uiMixedTypography               uiMessage = "win32.properties.MixedTypography"
	uiTextFormat                    uiMessage = "win32.properties.TextFormat"
	uiTextFormatHelp                uiMessage = "win32.properties.TextFormatHelp"
	uiFont                          uiMessage = "win32.properties.Font"
	uiFontSize                      uiMessage = "win32.properties.FontSize"
	uiSmallerType                   uiMessage = "win32.properties.SmallerType"
	uiLargerType                    uiMessage = "win32.properties.LargerType"
	uiTypeSizes                     uiMessage = "win32.properties.TypeSizes"
	uiRegular                       uiMessage = "win32.properties.Regular"
	uiBold                          uiMessage = "win32.properties.Bold"
	uiItalic                        uiMessage = "win32.properties.Italic"
	uiUnderline                     uiMessage = "win32.properties.Underline"
	uiAlignLeft                     uiMessage = "ui.zarovnat.vlevo.49f20a229f"
	uiAlignCenter                   uiMessage = "win32.properties.AlignCenter"
	uiAlignRight                    uiMessage = "ui.zarovnat.vpravo.564917d6d5"
	uiJustify                       uiMessage = "win32.properties.Justify"
	uiTextWidth                     uiMessage = "win32.properties.TextWidth"
	uiLineSpacing                   uiMessage = "win32.properties.LineSpacing"
	uiTracking                      uiMessage = "win32.properties.Tracking"
	uiTextWidthHelp                 uiMessage = "win32.properties.TextWidthHelp"
	uiLineSpacingHelp               uiMessage = "win32.properties.LineSpacingHelp"
	uiTrackingHelp                  uiMessage = "win32.properties.TrackingHelp"
	uiCopyText                      uiMessage = "win32.properties.CopyText"
	uiUndoTextEdit                  uiMessage = "win32.properties.UndoTextEdit"
	uiOCRSelection                  uiMessage = "win32.properties.OCRSelection"
	uiWarnFlattenedText             uiMessage = "win32.properties.WarnFlattenedText"
	uiWarnFlattenedTransparency     uiMessage = "win32.properties.WarnFlattenedTransparency"
	uiEmptyPageRange                uiMessage = "win32.properties.EmptyPageRange"
	uiInvalidPageRange              uiMessage = "win32.properties.InvalidPageRange"
	uiSelectCMYKFile                uiMessage = "win32.properties.SelectCMYKFile"
	uiSelectExportSettings          uiMessage = "win32.properties.SelectExportSettings"
	uiSelectCertificate             uiMessage = "win32.properties.SelectCertificate"
	uiInvalidTextMetrics            uiMessage = "win32.properties.InvalidTextMetrics"
	uiSelectValidFile               uiMessage = "win32.properties.SelectValidFile"
	uiSelectExistingFolder          uiMessage = "win32.properties.SelectExistingFolder"
)

// Native property labels and reports that the shared interface catalog does not cover.
const (
	uiIconHelpObjectPoint uiMessage = "win32.properties.iconHelp.ObjectPoint"
	uiIconHelpObjectRect uiMessage = "win32.properties.iconHelp.ObjectRect"
	uiIconHelpObjectLasso uiMessage = "win32.properties.iconHelp.ObjectLasso"
	uiIconHelpObjectCopy uiMessage = "win32.properties.iconHelp.ObjectCopy"
	uiIconHelpObjectPaste uiMessage = "win32.properties.iconHelp.ObjectPaste"
	uiIconHelpObjectDuplicate uiMessage = "win32.properties.iconHelp.ObjectDuplicate"
	uiIconHelpObjectRemove uiMessage = "win32.properties.iconHelp.ObjectRemove"
	uiIconHelpObjectUndo uiMessage = "win32.properties.iconHelp.ObjectUndo"
)

const (
	uiIconFileOpenKey uiMessage = "win32.properties.iconFileOpenKey"
	uiIconFileSaveKey uiMessage = "win32.properties.iconFileSaveKey"
	uiIconFileSaveAsKey uiMessage = "win32.properties.iconFileSaveAsKey"
	uiIconFilePrintKey uiMessage = "win32.properties.iconFilePrintKey"
	uiIconHelpFileDefault uiMessage = "win32.properties.iconHelpFileDefault"
	uiIconHelpFileOpen uiMessage = "win32.properties.iconHelpFileOpen"
	uiIconHelpFileSave uiMessage = "win32.properties.iconHelpFileSave"
	uiIconHelpFileSaveAs uiMessage = "win32.properties.iconHelpFileSaveAs"
	uiIconHelpFileExport uiMessage = "win32.properties.iconHelpFileExport"
	uiIconHelpFilePrint uiMessage = "win32.properties.iconHelpFilePrint"
	uiIconHelpViewDefault uiMessage = "win32.properties.iconHelpViewDefault"
	uiIconHelpViewFullscreen uiMessage = "win32.properties.iconHelpViewFullscreen"
	uiIconHelpViewCompare uiMessage = "win32.properties.iconHelpViewCompare"
	uiIconHelpViewCompareClose uiMessage = "win32.properties.iconHelpViewCompareClose"
	uiIconHelpViewPages uiMessage = "win32.properties.iconHelpViewPages"
	uiIconHelpViewContinuous uiMessage = "win32.properties.iconHelpViewContinuous"
	uiIconHelpViewOverview uiMessage = "win32.properties.iconHelpViewOverview"
	uiIconHelpViewFitPage uiMessage = "win32.properties.iconHelpViewFitPage"
	uiIconHelpViewFitWidth uiMessage = "win32.properties.iconHelpViewFitWidth"
	uiIconHelpViewActual uiMessage = "win32.properties.iconHelpViewActual"
	uiIconHelpViewOverviewFit uiMessage = "win32.properties.iconHelpViewOverviewFit"
)

const (
	uiIconHelpTextSelectDefault uiMessage = "win32.properties.iconHelpTextSelectDefault"
	uiIconHelpTextCursor uiMessage = "win32.properties.iconHelpTextCursor"
	uiIconHelpTextRectangle uiMessage = "win32.properties.iconHelpTextRectangle"
	uiIconHelpTextLasso uiMessage = "win32.properties.iconHelpTextLasso"
	uiIconHelpTextCrossing uiMessage = "win32.properties.iconHelpTextCrossing"
	uiIconHelpTextFrame uiMessage = "win32.properties.iconHelpTextFrame"
	uiIconHelpTextSizeDefault uiMessage = "win32.properties.iconHelpTextSizeDefault"
	uiIconHelpTextStyleDefault uiMessage = "win32.properties.iconHelpTextStyleDefault"
	uiIconHelpTextRegular uiMessage = "win32.properties.iconHelpTextRegular"
	uiIconHelpTextBold uiMessage = "win32.properties.iconHelpTextBold"
	uiIconHelpTextItalic uiMessage = "win32.properties.iconHelpTextItalic"
	uiIconHelpTextUnderline uiMessage = "win32.properties.iconHelpTextUnderline"
	uiTextStrike uiMessage = "win32.text.Strike"
	uiTextStrikeHelp uiMessage = "win32.text.StrikeHelp"
	uiTextAdvancedTypography uiMessage = "win32.text.AdvancedTypography"
	uiTextAdvancedScope uiMessage = "win32.text.ScriptScope"
	uiTextBaselineShift uiMessage = "win32.text.BaselineShift"
	uiTextBaselineShiftHelp uiMessage = "win32.text.BaselineShiftHelp"
	uiTextInvalidBaselineShift uiMessage = "win32.text.InvalidBaselineShift"
	uiTextCharScale uiMessage = "win32.text.CharScale"
	uiTextCharScaleHelp uiMessage = "win32.text.CharScaleHelp"
	uiTextCharScalePresets uiMessage = "win32.text.CharScalePresets"
	uiTextInvalidCharScale uiMessage = "win32.text.InvalidCharScale"
	uiTextWordSpace uiMessage = "win32.text.WordSpace"
	uiTextWordSpaceHelp uiMessage = "win32.text.WordSpaceHelp"
	uiTextInvalidWordSpace uiMessage = "win32.text.InvalidWordSpace"
	uiTextWordSpaceCapacity uiMessage = "win32.text.WordSpaceCapacity"
	uiTextParagraphAdvanced uiMessage = "win32.text.ParagraphAdvanced"
	uiTextParagraphBefore uiMessage = "win32.text.ParagraphBefore"
	uiTextParagraphAfter uiMessage = "win32.text.ParagraphAfter"
	uiTextParagraphSpacingHelp uiMessage = "win32.text.ParagraphSpacingHelp"
	uiTextInvalidParagraphSpacing uiMessage = "win32.text.InvalidParagraphSpacing"
	uiTextParagraphLeft uiMessage = "win32.text.ParagraphLeft"
	uiTextParagraphRight uiMessage = "win32.text.ParagraphRight"
	uiTextParagraphFirst uiMessage = "win32.text.ParagraphFirst"
	uiTextParagraphIndentHelp uiMessage = "win32.text.ParagraphIndentHelp"
	uiTextInvalidSideIndent uiMessage = "win32.text.InvalidSideIndent"
	uiTextInvalidFirstIndent uiMessage = "win32.text.InvalidFirstIndent"
	uiTextTooManyParagraphs uiMessage = "win32.text.TooManyParagraphs"
	uiTextIndentLess uiMessage = "win32.text.IndentLess"
	uiTextIndentMore uiMessage = "win32.text.IndentMore"
	uiTextSmallCaps uiMessage = "win32.text.SmallCaps"
	uiTextSmallCapsHelp uiMessage = "win32.text.SmallCapsHelp"
	uiTextSuperscript uiMessage = "win32.text.Superscript"
	uiTextSubscript uiMessage = "win32.text.Subscript"
	uiTextSuperscriptHelp uiMessage = "win32.text.SuperscriptHelp"
	uiTextSubscriptHelp uiMessage = "win32.text.SubscriptHelp"
	uiIconHelpTextAlignmentDefault uiMessage = "win32.properties.iconHelpTextAlignmentDefault"
	uiIconHelpTextAlignLeft uiMessage = "win32.properties.iconHelpTextAlignLeft"
	uiIconHelpTextAlignCenter uiMessage = "win32.properties.iconHelpTextAlignCenter"
	uiIconHelpTextAlignRight uiMessage = "win32.properties.iconHelpTextAlignRight"
	uiIconHelpTextJustify uiMessage = "win32.properties.iconHelpTextJustify"
	uiIconHelpTextMetricsDefault uiMessage = "win32.properties.iconHelpTextMetricsDefault"
	uiIconHelpTextActionsDefault uiMessage = "win32.properties.iconHelpTextActionsDefault"
	uiIconHelpTextCopy uiMessage = "win32.properties.iconHelpTextCopy"
	uiIconHelpTextUndo uiMessage = "win32.properties.iconHelpTextUndo"
	uiIconHelpTextOCR uiMessage = "win32.properties.iconHelpTextOCR"
	uiIconHelpOCRDefault uiMessage = "win32.properties.iconHelpOCRDefault"
	uiIconHelpOCRRun uiMessage = "win32.properties.iconHelpOCRRun"
	uiIconHelpOCRUndo uiMessage = "win32.properties.iconHelpOCRUndo"
)

const (
	uiIconHelpProofPlatesDefault uiMessage = "win32.properties.iconHelpProofPlatesDefault"
	uiIconHelpProofAll uiMessage = "win32.properties.iconHelpProofAll"
	uiIconHelpProofNone uiMessage = "win32.properties.iconHelpProofNone"
	uiIconHelpProofScanDefault uiMessage = "win32.properties.iconHelpProofScanDefault"
	uiIconHelpProofScanAll uiMessage = "win32.properties.iconHelpProofScanAll"
	uiIconHelpProofScanSelected uiMessage = "win32.properties.iconHelpProofScanSelected"
	uiIconHelpProofConvert uiMessage = "win32.properties.iconHelpProofConvert"
	uiIconHelpProofBrowse uiMessage = "win32.properties.iconHelpProofBrowse"
)

const (
	uiIconHelpPagesMove uiMessage = "win32.properties.iconHelpPagesMove"
	uiIconHelpPagesBack uiMessage = "win32.properties.iconHelpPagesBack"
	uiIconHelpPagesAhead uiMessage = "win32.properties.iconHelpPagesAhead"
	uiIconHelpPagesRotateLeft uiMessage = "win32.properties.iconHelpPagesRotateLeft"
	uiIconHelpPagesRotateRight uiMessage = "win32.properties.iconHelpPagesRotateRight"
	uiIconHelpPagesDelete uiMessage = "win32.properties.iconHelpPagesDelete"
	uiIconHelpPagesUndo uiMessage = "win32.properties.iconHelpPagesUndo"
	uiIconHelpPagesSaveDefault uiMessage = "win32.properties.iconHelpPagesSaveDefault"
	uiIconHelpPagesSave uiMessage = "win32.properties.iconHelpPagesSave"
)

const (
	uiIconHelpMergeAdd uiMessage = "win32.properties.iconHelpMergeAdd"
	uiIconHelpMergeOpen uiMessage = "win32.properties.iconHelpMergeOpen"
	uiIconHelpMergeSelected uiMessage = "win32.properties.iconHelpMergeSelected"
	uiIconHelpMergeOrder uiMessage = "win32.properties.iconHelpMergeOrder"
	uiIconHelpMergeUp uiMessage = "win32.properties.iconHelpMergeUp"
	uiIconHelpMergeDown uiMessage = "win32.properties.iconHelpMergeDown"
	uiIconHelpMergeRemove uiMessage = "win32.properties.iconHelpMergeRemove"
	uiIconHelpMergeInspectDefault uiMessage = "win32.properties.iconHelpMergeInspectDefault"
	uiIconHelpMergeInspect uiMessage = "win32.properties.iconHelpMergeInspect"
	uiIconHelpMergeSave uiMessage = "win32.properties.iconHelpMergeSave"
	uiIconHelpSplitRun uiMessage = "win32.properties.iconHelpSplitRun"
)

const (
	uiIconHelpExportDefault uiMessage = "win32.properties.iconHelpExportDefault"
	uiIconHelpExportRun uiMessage = "win32.properties.iconHelpExportRun"
	uiIconHelpExportICC uiMessage = "win32.properties.iconHelpExportICC"
	uiIconHelpExportGrayICC uiMessage = "win32.properties.iconHelpExportGrayICC"
	uiIconHelpExportReset uiMessage = "win32.properties.iconHelpExportReset"
	uiIconHelpSignCertificate uiMessage = "win32.properties.iconHelpSignCertificate"
	uiIconHelpSignRun uiMessage = "win32.properties.iconHelpSignRun"
	uiIconHelpSignTrust uiMessage = "win32.properties.iconHelpSignTrust"
	uiIconHelpSignVerify uiMessage = "win32.properties.iconHelpSignVerify"
)

const (
	uiIconSearchClear uiMessage = "win32.properties.iconSearchClear"
	uiIconHelpSearchDefault uiMessage = "win32.properties.iconHelpSearchDefault"
	uiIconHelpSearchRun uiMessage = "win32.properties.iconHelpSearchRun"
	uiIconHelpSearchClear uiMessage = "win32.properties.iconHelpSearchClear"
	uiIconHelpSearchPrevious uiMessage = "win32.properties.iconHelpSearchPrevious"
	uiIconHelpSearchNext uiMessage = "win32.properties.iconHelpSearchNext"
)

const (
	uiIconGridHide uiMessage = "win32.properties.iconGridHide"
	uiIconHelpGridDefault uiMessage = "win32.properties.iconHelpGridDefault"
	uiIconHelpGridToggle uiMessage = "win32.properties.iconHelpGridToggle"
	uiIconHelpGridShown uiMessage = "win32.properties.iconHelpGridShown"
)

const (
	uiIconHelpObjectCrossing uiMessage = "win32.properties.iconHelpObjectCrossing"
	uiIconHelpCropShapes uiMessage = "win32.properties.iconHelpCropShapes"
	uiIconHelpCropRectangle uiMessage = "win32.properties.iconHelpCropRectangle"
	uiIconHelpCropSquare uiMessage = "win32.properties.iconHelpCropSquare"
	uiIconHelpCropOval uiMessage = "win32.properties.iconHelpCropOval"
	uiIconHelpCropCircle uiMessage = "win32.properties.iconHelpCropCircle"
	uiIconHelpCropActions uiMessage = "win32.properties.iconHelpCropActions"
	uiIconHelpCropApply uiMessage = "win32.properties.iconHelpCropApply"
	uiIconHelpCropCancel uiMessage = "win32.properties.iconHelpCropCancel"
	uiIconHelpCropReset uiMessage = "win32.properties.iconHelpCropReset"
	uiIconHelpCropZoom uiMessage = "win32.properties.iconHelpCropZoom"
)

const (
	uiIconHelpResultsDefault uiMessage = "win32.properties.iconHelpResultsDefault"
	uiIconHelpBookmarkList uiMessage = "win32.properties.iconHelpBookmarkList"
	uiIconHelpBookmarkNew uiMessage = "win32.properties.iconHelpBookmarkNew"
	uiIconHelpBookmarkCollapse uiMessage = "win32.properties.iconHelpBookmarkCollapse"
	uiIconHelpBookmarkExpand uiMessage = "win32.properties.iconHelpBookmarkExpand"
	uiIconHelpBookmarkEdit uiMessage = "win32.properties.iconHelpBookmarkEdit"
	uiIconHelpBookmarkCurrent uiMessage = "win32.properties.iconHelpBookmarkCurrent"
	uiIconHelpBookmarkApply uiMessage = "win32.properties.iconHelpBookmarkApply"
	uiIconHelpBookmarkUndo uiMessage = "win32.properties.iconHelpBookmarkUndo"
)

const (
	uiIconHelpLayerDefault uiMessage = "win32.properties.iconHelpLayerDefault"
	uiIconHelpLayerBranch uiMessage = "win32.properties.iconHelpLayerBranch"
	uiIconHelpLayerSelectableBranch uiMessage = "win32.properties.iconHelpLayerSelectableBranch"
	uiIconHelpLayerObject uiMessage = "win32.properties.iconHelpLayerObject"
	uiIconHelpLayerUnavailable uiMessage = "win32.properties.iconHelpLayerUnavailable"
	uiIconHelpLayerOCG uiMessage = "win32.properties.iconHelpLayerOCG"
	uiIconHelpLayerHiddenText uiMessage = "win32.properties.iconHelpLayerHiddenText"
	uiIconHelpLayerHiddenTextUnavailable uiMessage = "win32.properties.iconHelpLayerHiddenTextUnavailable"
)

const (
	uiIconHelpThumbnailBrowse uiMessage = "win32.properties.iconHelpThumbnailBrowse"
	uiIconHelpThumbnailEdit uiMessage = "win32.properties.iconHelpThumbnailEdit"
	uiIconHelpThumbnailCompare uiMessage = "win32.properties.iconHelpThumbnailCompare"
)

var propertyTranslations = map[uiMessage]uiTranslation{
	uiIconHelpThumbnailBrowse: {Czech: "Dvojklik otevře stránku. Ctrl + kolečko mění velikost náhledů.", English: "Double-click to open a page. Ctrl + mouse wheel changes thumbnail size."},
	uiIconHelpThumbnailEdit: {Czech: "Ctrl/Shift vybírá stránky, tažením změníte pořadí. Pravé tlačítko otevře nabídku, Ctrl + kolečko mění velikost náhledů.", English: "Ctrl/Shift selects pages; drag to reorder. Right-click for the menu; Ctrl + mouse wheel resizes thumbnails."},
	uiIconHelpThumbnailCompare: {Czech: "Dvojklik otevře stránku, tažením lze přemístit či vložit stránky mezi dokumenty. Ctrl + kolečko mění velikost náhledů.", English: "Double-click to open a page; drag to reorder or insert pages between documents. Ctrl + mouse wheel resizes thumbnails."},
	uiIconHelpLayerDefault: {Czech: "Oko a zámek u objektu mění pracovní náhled a výběr. Řádky vrstev PDF ukazují stav uložený v souboru.", English: "Use an object's eye and lock to control the preview and selection. PDF layer rows show the saved state."},
	uiIconHelpLayerBranch: {Czech: "Kliknutím nebo šipkami vlevo/vpravo sbalíte či rozbalíte větev.", English: "Click or use Left/Right to collapse or expand the branch."},
	uiIconHelpLayerSelectableBranch: {Czech: "Klikněte na objekt pro výběr, na šipku pro sbalení či rozbalení větve.", English: "Click the object to select it, or the arrow to collapse or expand its branch."},
	uiIconHelpLayerObject: {Czech: "Kliknutím nebo Enter vyberete objekt. Shift a Ctrl upravují výběr.", English: "Click or press Enter to select the object. Shift and Ctrl modify selection."},
	uiIconHelpLayerUnavailable: {Czech: "Položka je pouze v přehledu; v tomto zobrazení ji nelze vybrat.", English: "This item is listed for reference and cannot be selected in this view."},
	uiIconHelpLayerOCG: {Czech: "Oko a zámek označují výchozí stav PDF vrstvy. Nejsou to přepínače.", English: "The eye and lock indicate the PDF layer's default state. They are not switches."},
	uiIconHelpLayerHiddenText: {Czech: "Oko označuje neviditelný text. Dostupný text lze vybrat.", English: "The eye indicates invisible text. Available text can be selected."},
	uiIconHelpLayerHiddenTextUnavailable: {Czech: "Oko označuje neviditelný text. Tuto položku nelze vybrat.", English: "The eye indicates invisible text. This item cannot be selected."},
	uiIconHelpResultsDefault: {Czech: "Vyberte výsledek nebo přejděte šipkami na předchozí či další výskyt.", English: "Select a result or use the arrows to go to the previous or next match."},
	uiIconHelpBookmarkList: {Czech: "Vyberte záložku ze stromu nebo vytvořte novou.", English: "Select a bookmark in the tree or create a new one."},
	uiIconHelpBookmarkNew: {Czech: "Připraví novou záložku pro aktuální stranu. Potvrďte ji tlačítkem Použít úpravu.", English: "Prepare a new bookmark for the current page. Confirm it with Apply edit."},
	uiIconHelpBookmarkCollapse: {Czech: "Sbalí potomky vybrané záložky pouze ve stromu.", English: "Collapse the selected bookmark's children in the tree only."},
	uiIconHelpBookmarkExpand: {Czech: "Rozbalí potomky vybrané záložky ve stromu.", English: "Expand the selected bookmark's children in the tree."},
	uiIconHelpBookmarkEdit: {Czech: "Zadejte název a cílovou stranu záložky, poté potvrďte úpravu.", English: "Enter the bookmark name and target page, then apply the edit."},
	uiIconHelpBookmarkCurrent: {Czech: "Nastaví cílovou stranu záložky na právě zobrazenou stranu.", English: "Set the bookmark target to the currently displayed page."},
	uiIconHelpBookmarkApply: {Czech: "Použije zadaný název a cílovou stranu v pracovní verzi PDF.", English: "Apply the entered name and target page to the working PDF."},
	uiIconHelpBookmarkUndo: {Czech: "Vrátí poslední krok historie dokumentu, nejen změnu záložky.", English: "Undo the last document history step, not just a bookmark change."},
	uiIconHelpObjectCrossing: {Czech: "Vyberte objekty protnuté otevřenou čárou.", English: "Select objects intersected by an open line."},
	uiIconHelpCropShapes: {Czech: "Zvolte tvar výřezu. Čtverec a kruh mají poměr stran 1 : 1.", English: "Choose the crop shape. Square and circle lock the aspect ratio to 1:1."},
	uiIconHelpCropRectangle: {Czech: "Vyznačte obdélníkový výřez obrázku.", English: "Mark a rectangular image crop."},
	uiIconHelpCropSquare: {Czech: "Vyznačte čtvercový výřez s poměrem stran 1 : 1.", English: "Mark a square crop with a 1:1 aspect ratio."},
	uiIconHelpCropOval: {Czech: "Vyznačte oválný výřez obrázku.", English: "Mark an oval image crop."},
	uiIconHelpCropCircle: {Czech: "Vyznačte kruhový výřez s poměrem stran 1 : 1.", English: "Mark a circular crop with a 1:1 aspect ratio."},
	uiIconHelpCropActions: {Czech: "Potvrďte nebo zrušte rozpracovaný výřez; existující masku lze obnovit.", English: "Confirm or cancel the pending crop; an existing mask can be reset."},
	uiIconHelpCropApply: {Czech: "Použije rozpracovaný výřez na vybraný obrázek.", English: "Apply the pending crop to the selected image."},
	uiIconHelpCropCancel: {Czech: "Zruší rozpracovaný ořez bez použití změn.", English: "Cancel the pending crop without applying changes."},
	uiIconHelpCropReset: {Czech: "Obnoví obrázek odstraněním existující ořezové masky.", English: "Restore the image by removing the existing crop mask."},
	uiIconHelpCropZoom: {Czech: "Změňte měřítko obsahu uvnitř ořezové masky.", English: "Change the scale of the image inside the crop mask."},
	uiIconGridHide: {Czech: "Skrýt mřížku", English: "Hide grid"},
	uiIconHelpGridDefault: {Czech: "Mřížka pomáhá s orientací v náhledu; není součástí PDF.", English: "The grid helps with layout in the preview; it is not part of the PDF."},
	uiIconHelpGridToggle: {Czech: "Zobrazí mřížku s hlavními čarami po 5 mm a jemnými po 1 mm.", English: "Show a grid with major lines every 5 mm and minor lines every 1 mm."},
	uiIconHelpGridShown: {Czech: "Mřížka je zobrazena pouze v náhledu. Kliknutím ji skryjete.", English: "The grid is visible only in the preview. Click to hide it."},
	uiIconSearchClear: {Czech: "Vymazat hledání", English: "Clear search"},
	uiIconHelpSearchDefault: {Czech: "Hledání probíhá při psaní. Mezi nalezenými výskyty přecházejte šipkami.", English: "Search runs as you type. Use the arrows to navigate between matches."},
	uiIconHelpSearchRun: {Czech: "Znovu spustí hledání zadaného textu v dokumentu.", English: "Run the search again for the entered text."},
	uiIconHelpSearchClear: {Czech: "Vymaže dotaz a dočasné výsledky, nikoli obsah PDF.", English: "Clear the query and temporary results, not the PDF content."},
	uiIconHelpSearchPrevious: {Czech: "Přejde na předchozí nalezený výskyt textu.", English: "Go to the previous text match."},
	uiIconHelpSearchNext: {Czech: "Přejde na další nalezený výskyt textu.", English: "Go to the next text match."},
	uiIconHelpExportDefault: {Czech: "Vyberte nastavení exportu a uložte výsledek do nového PDF.", English: "Choose export settings and save the result to a new PDF."},
	uiIconHelpExportRun: {Czech: "Otevře dialog uložení PDF podle zvoleného nastavení exportu.", English: "Open the save dialog using the selected PDF export settings."},
	uiIconHelpExportICC: {Czech: "Vyberte soubor vlastního výstupního CMYK profilu ICC nebo ICM.", English: "Choose a custom output CMYK ICC or ICM profile file."},
	uiIconHelpExportGrayICC: {Czech: "Vyberte soubor vlastního šedého profilu ICC nebo ICM.", English: "Choose a custom grayscale ICC or ICM profile file."},
	uiIconHelpExportReset: {Czech: "Obnoví výchozí parametry exportu a uloží předvolby.", English: "Restore default export parameters and save preferences."},
	uiIconHelpSignCertificate: {Czech: "Vyberte osobní certifikát PKCS#12 (.p12 nebo .pfx).", English: "Choose a personal PKCS#12 certificate (.p12 or .pfx)."},
	uiIconHelpSignRun: {Czech: "Uloží novou podepsanou kopii PDF pomocí zvoleného certifikátu.", English: "Save a new signed PDF copy using the selected certificate."},
	uiIconHelpSignTrust: {Czech: "Volitelně vyberte důvěryhodný kořenový certifikát k ověření.", English: "Optionally choose a trusted root certificate for verification."},
	uiIconHelpSignVerify: {Czech: "Zkontroluje podpisy v otevřeném PDF a zobrazí výsledky ověření.", English: "Check signatures in the open PDF and display verification results."},
	uiIconHelpMergeAdd: {Czech: "Přidá jeden nebo více PDF souborů z disku.", English: "Add one or more PDF files from disk."},
	uiIconHelpMergeOpen: {Czech: "Přidá aktuálně otevřený dokument v jeho pracovní verzi.", English: "Add the currently open document in its working version."},
	uiIconHelpMergeSelected: {Czech: "Přidá pouze stránky označené v miniaturách.", English: "Add only the pages selected in thumbnails."},
	uiIconHelpMergeOrder: {Czech: "Upravte pořadí zdrojů nebo je odeberte ze seznamu.", English: "Reorder sources or remove them from the list."},
	uiIconHelpMergeUp: {Czech: "Posune vybraný zdroj před předchozí položku.", English: "Move the selected source before the previous entry."},
	uiIconHelpMergeDown: {Czech: "Posune vybraný zdroj za následující položku.", English: "Move the selected source after the next entry."},
	uiIconHelpMergeRemove: {Czech: "Odebere zdroj ze seznamu. Původní PDF zůstane beze změny.", English: "Remove the source from the list without changing the original PDF."},
	uiIconHelpMergeInspectDefault: {Czech: "U chráněného zdroje zadejte heslo pro načtení stran.", English: "Enter the password to read pages from a protected source."},
	uiIconHelpMergeInspect: {Czech: "Načte počet stran vybraného souboru s případným heslem.", English: "Read the selected file's page count using its password if needed."},
	uiIconHelpMergeSave: {Czech: "Otevře uložení sloučeného PDF do nového souboru.", English: "Open the save dialog for the merged PDF as a new file."},
	uiIconHelpSplitRun: {Czech: "Vyberte složku. Každá zvolená stránka se uloží jako samostatné PDF.", English: "Choose a folder. Each selected page is saved as a separate PDF."},
	uiIconHelpPagesMove: {Czech: "Přesune vybrané stránky na zadanou pozici v dokumentu.", English: "Move selected pages to the specified position in the document."},
	uiIconHelpPagesBack: {Czech: "Posune vybrané stránky o jednu pozici dopředu v pořadí.", English: "Move selected pages one position earlier in the order."},
	uiIconHelpPagesAhead: {Czech: "Posune vybrané stránky o jednu pozici dozadu v pořadí.", English: "Move selected pages one position later in the order."},
	uiIconHelpPagesRotateLeft: {Czech: "Otočí vybrané stránky o 90° doleva.", English: "Rotate selected pages 90° counterclockwise."},
	uiIconHelpPagesRotateRight: {Czech: "Otočí vybrané stránky o 90° doprava.", English: "Rotate selected pages 90° clockwise."},
	uiIconHelpPagesDelete: {Czech: "Odstraní vybrané stránky z pracovní verze. Nejméně jedna musí zůstat.", English: "Remove selected pages from the working version. At least one must remain."},
	uiIconHelpPagesUndo: {Czech: "Vrátí poslední dostupnou změnu dokumentu.", English: "Undo the last available document change."},
	uiIconHelpPagesSaveDefault: {Czech: "Uložte upravené pořadí a další změny do nové kopie PDF.", English: "Save the revised order and other changes to a new PDF copy."},
	uiIconHelpPagesSave: {Czech: "Otevře uložení upravené kopie PDF pod novým názvem.", English: "Open the save dialog for the edited PDF copy."},
	uiIconHelpProofPlatesDefault: {Czech: "Přepínejte viditelnost tiskových desek v náhledu.", English: "Toggle visibility of printing plates in the preview."},
	uiIconHelpProofAll: {Czech: "Zobrazí všechny tiskové desky v náhledu.", English: "Show all printing plates in the preview."},
	uiIconHelpProofNone: {Czech: "Skryje všechny tiskové desky pouze v náhledu.", English: "Hide all printing plates in the preview only."},
	uiIconHelpProofScanDefault: {Czech: "Změřte pokrytí celého PDF nebo stránek vybraných v miniaturách.", English: "Measure coverage in the whole PDF or pages selected in thumbnails."},
	uiIconHelpProofScanAll: {Czech: "Zkontroluje pokrytí tiskovými barvami v celém dokumentu.", English: "Check ink coverage throughout the document."},
	uiIconHelpProofScanSelected: {Czech: "Zkontroluje pokrytí pouze na stránkách vybraných v miniaturách.", English: "Check ink coverage only on pages selected in thumbnails."},
	uiIconHelpProofConvert: {Czech: "Převede celý aktuální dokument a otevře novou kopii PDF.", English: "Convert the entire current document and open a new PDF copy."},
	uiIconHelpProofBrowse: {Czech: "Vyberte soubor vlastního šedého profilu ICC nebo ICM.", English: "Choose a custom grayscale ICC or ICM profile file."},
	uiIconHelpTextSelectDefault: {Czech: "Vyberte způsob výběru nebo vytvoření textu.", English: "Choose how to select or create text."},
	uiIconHelpTextCursor: {Czech: "Kliknutím upravíte text nebo vložíte bodový text na volné místo.", English: "Click text to edit it or click an empty area to insert point text."},
	uiIconHelpTextRectangle: {Czech: "Tažením vyberete text a prvky v obdélníku.", English: "Drag to select text and items in a rectangle."},
	uiIconHelpTextLasso: {Czech: "Vyberte prvky uvnitř lasa. Dalším stiskem L přepnete na křížový výběr.", English: "Select items enclosed by the lasso. Press L again for crossing selection."},
	uiIconHelpTextCrossing: {Czech: "Otevřenou čárou vyberete protnuté prvky.", English: "Select intersected items with an open line."},
	uiIconHelpTextFrame: {Czech: "Tažením vymezíte nový odstavcový textový rámec.", English: "Drag to create a paragraph text frame."},
	uiIconHelpTextSizeDefault: {Czech: "Zvolte písmo a velikost v bodech; šipka nabídne předvolby.", English: "Choose font and size in points; the arrow opens presets."},
	uiIconHelpTextStyleDefault: {Czech: "Zvolte řez písma, podtržení nebo přeškrtnutí.", English: "Choose a font style, underline or strikethrough."},
	uiIconHelpTextRegular: {Czech: "Běžný řez písma.", English: "Regular font style."},
	uiIconHelpTextBold: {Czech: "Tučné písmo.", English: "Bold type."},
	uiIconHelpTextItalic: {Czech: "Kurzíva.", English: "Italic type."},
	uiIconHelpTextUnderline: {Czech: "Podtržený text.", English: "Underlined text."},
	uiIconHelpTextAlignmentDefault: {Czech: "Zvolte zarovnání odstavce.", English: "Choose paragraph alignment."},
	uiIconHelpTextAlignLeft: {Czech: "Zarovná text k levému okraji.", English: "Align text to the left."},
	uiIconHelpTextAlignCenter: {Czech: "Vystředí text v odstavci.", English: "Center text in the paragraph."},
	uiIconHelpTextAlignRight: {Czech: "Zarovná text k pravému okraji.", English: "Align text to the right."},
	uiIconHelpTextJustify: {Czech: "Zarovná text k oběma okrajům.", English: "Justify text to both edges."},
	uiIconHelpTextMetricsDefault: {Czech: "Upravte šířku, řádkování a mezery mezi znaky.", English: "Adjust width, line spacing and character spacing."},
	uiIconHelpTextActionsDefault: {Czech: "Pracujte s vybraným textem nebo rozpoznejte text ve výběru.", English: "Work with selected text or recognize text in a selection."},
	uiIconHelpTextCopy: {Czech: "Zkopíruje vybraný text do schránky.", English: "Copy selected text to the clipboard."},
	uiIconHelpTextUndo: {Czech: "Vrátí poslední dostupnou úpravu.", English: "Undo the last available edit."},
	uiIconHelpTextOCR: {Czech: "Rozpozná text ve vybrané oblasti bez editovatelného textu.", English: "Recognize text in a selected area without editable text."},
	uiIconHelpOCRDefault: {Czech: "Rozpoznejte text na zvolených stránkách nebo vraťte poslední OCR.", English: "Recognize text on selected pages or undo the last OCR."},
	uiIconHelpOCRRun: {Czech: "Spustí OCR pro zvolený rozsah a jazyk.", English: "Run OCR for the selected page scope and language."},
	uiIconHelpOCRUndo: {Czech: "Vrátí poslední OCR, pokud je stále poslední úpravou.", English: "Undo the last OCR if it is still the most recent edit."},
	uiIconFileOpenKey: {Czech: "Otevřít soubor · Ctrl+O", English: "Open file · Ctrl+O"},
	uiIconFileSaveKey: {Czech: "Uložit · Ctrl+S", English: "Save · Ctrl+S"},
	uiIconFileSaveAsKey: {Czech: "Uložit jako · Ctrl+Shift+S", English: "Save as · Ctrl+Shift+S"},
	uiIconFilePrintKey: {Czech: "Tisk · Ctrl+P", English: "Print · Ctrl+P"},
	uiIconHelpFileDefault: {Czech: "Otevřete, uložte, exportujte nebo vytiskněte PDF.", English: "Open, save, export or print a PDF."},
	uiIconHelpFileOpen: {Czech: "Otevře PDF z počítače v aplikaci.", English: "Open a PDF from your computer."},
	uiIconHelpFileSave: {Czech: "Uloží změny do aktuálního PDF.", English: "Save changes to the current PDF."},
	uiIconHelpFileSaveAs: {Czech: "Uloží dokument pod novým názvem nebo do jiného umístění.", English: "Save the document under a new name or to another location."},
	uiIconHelpFileExport: {Czech: "Otevře nastavení formátu a výstupu pro export PDF.", English: "Open PDF export format and output settings."},
	uiIconHelpFilePrint: {Czech: "Otevře nastavení tisku aktuálního dokumentu.", English: "Open print settings for the current document."},
	uiIconHelpViewDefault: {Czech: "Změňte uspořádání pracovní plochy nebo porovnejte dokumenty.", English: "Change the workspace layout or compare documents."},
	uiIconHelpViewFullscreen: {Czech: "Skryje okolní rozhraní. Návrat klávesou Esc nebo F11.", English: "Hide the surrounding interface. Return with Esc or F11."},
	uiIconHelpViewCompare: {Czech: "Zobrazí dva otevřené dokumenty vedle sebe.", English: "Display two open documents side by side."},
	uiIconHelpViewCompareClose: {Czech: "Ukončí porovnání a obnoví zobrazení jednoho dokumentu.", English: "End comparison and restore a single-document view."},
	uiIconHelpViewPages: {Czech: "Zobrazení po stránkách. Kliknutím přepnete na souvislé.", English: "Page-by-page view. Click to switch to continuous view."},
	uiIconHelpViewContinuous: {Czech: "Souvislé zobrazení. Kliknutím přepnete na zobrazení po stránkách.", English: "Continuous view. Click to switch to page-by-page view."},
	uiIconHelpViewOverview: {Czech: "Zobrazí přehled miniatur stránek dokumentu.", English: "Show an overview of the document's page thumbnails."},
	uiIconHelpViewFitPage: {Czech: "Přizpůsobí celou stránku pracovní ploše.", English: "Fit the entire page to the workspace."},
	uiIconHelpViewFitWidth: {Czech: "Přizpůsobí šířku stránky pracovní ploše.", English: "Fit the page width to the workspace."},
	uiIconHelpViewActual: {Czech: "Zobrazí stránku ve skutečné velikosti 100 %.", English: "Display the page at actual size, 100%."},
	uiIconHelpViewOverviewFit: {Czech: "Otevře vybranou stránku z přehledu na výšku pracovní plochy.", English: "Open the selected page from the overview fitted to the workspace height."},
	uiIconHelpObjectPoint: {Czech: "Kliknutím vyberete objekt, tažením ho přesunete.", English: "Click to select an object; drag to move it."},
	uiIconHelpObjectRect: {Czech: "Tažením vyberete objekty v obdélníku.", English: "Drag a rectangle to select objects."},
	uiIconHelpObjectLasso: {Czech: "Laso uzavřete Enterem. Dalším stiskem přepnete křížový výběr.", English: "Close the lasso with Enter. Press again for crossing selection."},
	uiIconHelpObjectCopy: {Czech: "Zkopíruje vybrané objekty do schránky aplikace.", English: "Copy selected objects to the application clipboard."},
	uiIconHelpObjectPaste: {Czech: "Vloží objekty ze schránky aplikace do dokumentu.", English: "Paste objects from the application clipboard into the document."},
	uiIconHelpObjectDuplicate: {Czech: "Vytvoří kopii vybraných objektů.", English: "Duplicate the selected objects."},
	uiIconHelpObjectRemove: {Czech: "Odstraní vybrané objekty. Změnu lze vrátit.", English: "Delete selected objects. The change can be undone."},
	uiIconHelpObjectUndo: {Czech: "Vrátí poslední dostupnou změnu dokumentu.", English: "Undo the last available document change."},
	uiMergeSourcePageCount:          {Czech: "Strany k přidání · ve zdroji %d", English: "Pages to add · source has %d"},
	uiReadPageCountFirst:            {Czech: "Nejprve načtěte počet stran.", English: "Read the page count first."},
	uiTargetPositionError:           {Czech: "Zadejte cílovou pozici od 1 do %d.", English: "Enter a target position from 1 to %d."},
	uiSearchStopped:                 {Czech: "Hledání zastaveno.", English: "Search stopped."},
	uiSearchingDocument:             {Czech: "Prohledávám dokument…", English: "Searching the document…"},
	uiSearchProgress:                {Czech: "Prohledáno %d z %d stran. Shod zatím %d.", English: "Searched %d of %d pages. Matches so far: %d."},
	uiSearchCount:                   {Czech: "Nalezené shody: %d", English: "Matches found: %d"},
	uiSearchLimit:                   {Czech: "Nalezené shody: %d\nZobrazeno prvních %d shod.", English: "Matches found: %d\nShowing the first %d matches."},
	uiNoSearchMatch:                 {Czech: "Žádná shoda v textové vrstvě PDF.", English: "No matches in the PDF text layer."},
	uiOutputIntentUnspecified:       {Czech: "Neuveden", English: "Unspecified"},
	uiDocumentInfo:                  {Czech: "%d stran\nVýstupní záměr PDF\n%s\nV paměti %d z %d stran", English: "%d pages\nPDF output intent\n%s\n%d of %d pages in memory"},
	uiProofInfo:                     {Czech: "Výstupní záměr\n%s\nSimulace  %s", English: "Output intent\n%s\nSimulation  %s"},
	uiPageSample:                    {Czech: "Str. %d · plocha / maximální tón · %d dpi", English: "Page %d · coverage / maximum tint · %d dpi"},
	uiPageTotal:                     {Czech: "z %d", English: "of %d"},
	uiNoEditableObject:              {Czech: "Na tomto místě není upravitelný objekt.", English: "There is no editable object here."},
	uiVectorShape:                   {Czech: "Vektorový tvar", English: "Vector shape"},
	uiSelectedImage:                 {Czech: "Obrázek", English: "Image"},
	uiSelectedWidget:                {Czech: "Formulářové pole", English: "Form field"},
	uiPDFGroup:                      {Czech: "Skupina PDF", English: "PDF group"},
	uiLayerObjectGroup:              {Czech: "Skupina", English: "Group"},
	uiSelectedObjects:               {Czech: "Vybrané objekty: %d", English: "Selected objects: %d"},
	uiMixedCanvasSelection:          {Czech: "Výběr · znaky %d, objekty %d", English: "Selection · %d characters, %d objects"},
	uiCanvasRegionUnavailable:       {Czech: "Obsah vyznačené oblasti se nepodařilo načíst.", English: "Could not load the contents of the selected area."},
	uiObjectsUnavailable:            {Czech: "Objekty na této straně nelze vybrat.", English: "Objects on this page cannot be selected."},
	uiPresetManualName:              {Czech: "Vlastní nastavení", English: "Custom settings"},
	uiPresetManualDescription:       {Czech: "Ruční volba barev, desky K, převodu textu a komprese.", English: "Set colors, K-only output, text conversion, and compression manually."},
	uiPresetPrintName:               {Czech: "PDF pro tisk", English: "PDF for print"},
	uiPresetPrintDescription:        {Czech: "Původní barvy a průhlednost. Obrázky do 300 dpi, bezeztrátová komprese.", English: "Original colors and transparency. Images up to 300 dpi with lossless compression."},
	uiPresetPressName:               {Czech: "PDF připravené pro tiskárnu", English: "Print-ready PDF"},
	uiPresetPressDescription:        {Czech: "Procesní barvy do CMYK se zvoleným ICC profilem. Obrázky do 300 dpi.", English: "Convert process colors to CMYK with the selected ICC profile. Images up to 300 dpi."},
	uiPresetDigitalSmallName:        {Czech: "Digitální PDF · malá velikost", English: "Digital PDF · small size"},
	uiPresetDigitalSmallDescription: {Czech: "sRGB pro obrazovku. Obrázky do 150 dpi a komprese JPEG.", English: "sRGB for screens. Images up to 150 dpi with JPEG compression."},
	uiPresetDigitalHighName:         {Czech: "Digitální PDF · vysoká kvalita", English: "Digital PDF · high quality"},
	uiPresetDigitalHighDescription:  {Czech: "sRGB pro obrazovku. Původní rozlišení obrázků a bezeztrátová komprese.", English: "sRGB for screens. Original image resolution with lossless compression."},
	uiPresetExportName:              {Czech: "PDF pro další zpracování", English: "PDF for further processing"},
	uiPresetExportDescription:       {Czech: "Kopie se zachováním původních barev, křivek, textu i průhlednosti.", English: "Copy with original colors, outlines, text, and transparency."},
	uiPresetFlattenName:             {Czech: "Zploštěné PDF", English: "Flattened PDF"},
	uiPresetFlattenDescription:      {Czech: "Každá strana jako jeden obraz v sRGB při 300 dpi. Text už nelze označovat.", English: "Each page becomes a 300 dpi sRGB image. Text cannot be selected."},
	uiPresetPdfx1AName:              {Czech: "PDF/X-1a:2003", English: "PDF/X-1a:2003"},
	uiPresetPdfx1ADescription:       {Czech: "Procesní CMYK s výstupním profilem ICC. Průhlednost se zploští při 300 dpi.", English: "Process CMYK with an ICC output profile. Transparency is flattened at 300 dpi."},
	uiPresetPdfx3Name:               {Czech: "PDF/X-3:2003", English: "PDF/X-3:2003"},
	uiPresetPdfx3Description:        {Czech: "Tisková varianta PDF/X-3 v procesním CMYK. Průhlednost se zploští při 300 dpi.", English: "PDF/X-3 print variant in process CMYK. Transparency is flattened at 300 dpi."},
	uiPresetPdfx4Name:               {Czech: "PDF/X-4", English: "PDF/X-4"},
	uiPresetPdfx4Description:        {Czech: "Výstupní profil CMYK pro tisk. Živá průhlednost a vektory se zachovají.", English: "CMYK output profile for print. Live transparency and vectors are preserved."},
	uiCollapseSection:               {Czech: "sbalit", English: "collapse"},
	uiExpandSection:                 {Czech: "rozbalit", English: "expand"},
	uiViewMode:                      {Czech: "Režim zobrazení", English: "View mode"},
	uiViewModeHelp:                  {Czech: "Ctrl + kolečko přiblíží PDF pod kurzorem. Tiskový rámeček určuje oblast zobrazenou v náhledu.", English: "Ctrl + mouse wheel zooms at the pointer. The page box determines the area shown in the preview."},
	uiLayoutGridHelp:                {Czech: "Hlavní čáry jsou po 5 mm a jemné po 1 mm. Mřížka se zobrazuje jen v náhledu.", English: "Main lines are spaced 5 mm apart and minor lines 1 mm apart. The grid appears only in the preview."},
	uiDocumentPassword:              {Czech: "Heslo k otevření PDF", English: "PDF open password"},
	uiDocumentPasswordHelp:          {Czech: "Zadejte heslo a načtěte otevřený dokument znovu.", English: "Enter the password and reload the open document."},
	uiViewFullscreen:                {Czech: "Zobrazit na celou obrazovku · F11", English: "Full screen · F11"},
	uiFlowContinuous:                {Czech: "Souvisle", English: "Continuous"},
	uiScreenBox:                     {Czech: "Rámeček PDF v náhledu", English: "Preview page box"},
	uiCropBox:                       {Czech: "Ořez zobrazení", English: "Crop box"},
	uiMediaBox:                      {Czech: "Celý arch", English: "Full sheet"},
	uiTrimBox:                       {Czech: "Čistý formát", English: "Trim box"},
	uiBleedBox:                      {Czech: "Spadávka", English: "Bleed box"},
	uiReloadPassword:                {Czech: "Načíst znovu s heslem", English: "Reload with password"},
	uiSaveExport:                    {Czech: "Uložit exportované PDF…", English: "Save exported PDF…"},
	uiExportPreset:                  {Czech: "Předvolba PDF", English: "PDF preset"},
	uiExportPresetHelp:              {Czech: "Předvolba určuje účel a výchozí nastavení exportu. Otevřením nápovědy zobrazíte popis vybrané předvolby.", English: "A preset sets the purpose and default export options. Open help for a description of the selected preset."},
	uiExportPages:                   {Czech: "Strany k exportu", English: "Pages to export"},
	uiExportPagesHelp:               {Czech: "Vyberte rozsah stran nebo použijte strany označené v panelu Náhledy.", English: "Enter a page range or use pages selected in the Thumbnails panel."},
	uiCustomRange:                   {Czech: "Vlastní výběr", English: "Custom range"},
	uiRangeExample:                  {Czech: "Např. 1, 3–5, 8", English: "e.g. 1, 3–5, 8"},
	uiOutputColor:                   {Czech: "Barevný výstup", English: "Output color"},
	uiOutputColorHelp:               {Czech: "Výstupní režim a profil ICC určují, jak se při exportu převedou barvy PDF.", English: "The output mode and ICC profile determine how PDF colors are converted during export."},
	uiKeepColors:                    {Czech: "Zachovat barvy", English: "Preserve colors"},
	uiGrayDevice:                    {Czech: "Stupně šedi · DeviceGray", English: "Grayscale · DeviceGray"},
	uiRichBlackK:                    {Czech: "Složená černá → K100", English: "Rich black → K100"},
	uiExplicitCMYK:                  {Czech: "Pouze K · explicitní CMYK", English: "K only · explicit CMYK"},
	uiCustomOutputICC:               {Czech: "Vlastní výstupní profil ICC", English: "Custom output ICC profile"},
	uiBrowseICC:                     {Czech: "Vybrat ICC…", English: "Choose ICC…"},
	uiGrayConversionICC:             {Czech: "ICC profil převodu na stupně šedi", English: "Grayscale conversion ICC profile"},
	uiGrayProofICC:                  {Czech: "ICC profil převodu do šedi", English: "Grayscale conversion ICC profile"},
	uiAutomaticFromDocument:         {Czech: "Automaticky podle dokumentu", English: "Automatic from document"},
	uiGrayGamma22:                   {Czech: "Gray Gamma 2.2", English: "Gray Gamma 2.2"},
	uiGrayGamma18:                   {Czech: "Gray Gamma 1.8", English: "Gray Gamma 1.8"},
	uiCustomGrayICC:                 {Czech: "Vlastní ICC Gray…", English: "Custom Gray ICC…"},
	uiKOutputProfile:                {Czech: "Výstupní CMYK profil pro K", English: "CMYK output profile for K"},
	uiConvertTextOutlines:           {Czech: "Převést text na křivky", English: "Convert text to outlines"},
	uiRemovePasswordRestrictions:    {Czech: "Pouze odstranit omezení heslem", English: "Only remove password restrictions"},
	uiAllowKRaster:                  {Czech: "Povolit rastrovou opravu K (%d dpi)", English: "Allow K raster repair (%d dpi)"},
	uiExportParameters:              {Czech: "Parametry exportu", English: "Export parameters"},
	uiExportParametersHelp:          {Czech: "U ručního exportu lze nastavit převod barev, převzorkování obrázků, kompresi a rozlišení kontroly desek.", English: "Manual export lets you set color conversion, image resampling, compression, and plate-check resolution."},
	uiRenderingIntent:               {Czech: "Záměr reprodukce", English: "Rendering intent"},
	uiBlackPoint:                    {Czech: "Černý bod", English: "Black point"},
	uiImages:                        {Czech: "Obrázky", English: "Images"},
	uiCompression:                   {Czech: "Komprese", English: "Compression"},
	uiPlateCheck:                    {Czech: "Kontrola desek", English: "Plate check"},
	uiKRepair:                       {Czech: "Oprava K", English: "K repair"},
	uiFromPDF:                       {Czech: "Podle PDF", English: "From PDF"},
	uiPerceptual:                    {Czech: "Perceptuální", English: "Perceptual"},
	uiRelative:                      {Czech: "Relativní", English: "Relative"},
	uiSaturation:                    {Czech: "Saturace", English: "Saturation"},
	uiAbsolute:                      {Czech: "Absolutní", English: "Absolute"},
	uiAutomatic:                     {Czech: "Automaticky", English: "Automatic"},
	uiTurnOn:                        {Czech: "Zapnout", English: "On"},
	uiTurnOff:                       {Czech: "Vypnout", English: "Off"},
	uiUnchanged:                     {Czech: "Beze změny", English: "Unchanged"},
	uiResolution75:                  {Czech: "75 dpi", English: "75 dpi"},
	uiResolution150:                 {Czech: "150 dpi", English: "150 dpi"},
	uiResolution300:                 {Czech: "300 dpi", English: "300 dpi"},
	uiResolution600:                 {Czech: "600 dpi", English: "600 dpi"},
	uiAutomaticCompression:          {Czech: "Automatická", English: "Automatic"},
	uiLossless:                      {Czech: "Bezeztrátová", English: "Lossless"},
	uiResetExport:                   {Czech: "Obnovit výchozí parametry", English: "Restore defaults"},
	uiSignDocumentHelp:              {Czech: "K vytvoření podpisu vyberte osobní certifikát PKCS#12, zadejte jeho heslo a uložte podepsanou kopii.", English: "Select a personal PKCS#12 certificate, enter its password, and save a signed copy."},
	uiPKCSFile:                      {Czech: "Certifikát PKCS#12 (.p12 nebo .pfx)", English: "PKCS#12 certificate (.p12 or .pfx)"},
	uiPropertyNoShortcut:            {Czech: "Tato sekce nemá vlastní zkratky.", English: "This section has no dedicated shortcuts."},
	uiPropertyTab:                   {Czech: "Další nebo předchozí ovládací prvek", English: "Next or previous control"},
	uiPropertyCloseTab:              {Czech: "Zavřít PDF", English: "Close PDF"},
	uiPropertySwitchTab:             {Czech: "Další nebo předchozí dokumentová karta", English: "Next or previous document tab"},
	uiPropertySearchResults:         {Czech: "Další nebo předchozí výsledek hledání", English: "Next or previous search result"},
	uiPropertyZoom:                  {Czech: "Přiblížit nebo oddálit stránku", English: "Zoom page in or out"},
	uiPropertyFullscreen:            {Czech: "Zapnout nebo opustit celou obrazovku", English: "Enter or exit full screen"},
	uiPropertyPageOrder:             {Czech: "Předchozí nebo následující stránka", English: "Previous or next page"},
	uiPropertyScroll:                {Czech: "Posun zobrazení", English: "Scroll the view"},
	uiPropertyPageEnds:              {Czech: "První nebo poslední stránka", English: "First or last page"},
	uiPropertySearchEnter:           {Czech: "Spustit hledání v poli nebo přejít na označený výsledek", English: "Search from the input or jump to the selected result"},
	uiPropertyApplyText:             {Czech: "Použít úpravu při psaní na stránce", English: "Apply changes while editing text on the page"},
	uiPropertyPointSelect:           {Czech: "Bodový výběr objektu", English: "Point selection"},
	uiPropertyRectSelect:            {Czech: "Obdélníkový výběr", English: "Rectangle selection"},
	uiPropertyLasso:                 {Czech: "Laso a druhým stiskem křížový výběr", English: "Lasso, then press again for Crossing Selection"},
	uiPropertyFinishLasso:           {Czech: "Dokončit laso nebo křížový výběr", English: "Finish the lasso or Crossing Selection"},
	uiPropertySelectModifiers:       {Czech: "Shift přidává, Ctrl přepíná označení a Shift+Ctrl odebírá.", English: "Shift adds to the selection, Ctrl toggles items and Shift+Ctrl removes items."},
	uiPropertyAltDrag:               {Czech: "Alt + tažení uvnitř výběru  ·  Přesunout výběr", English: "Alt + drag inside selection  ·  Move selection"},
	uiPropertySkewDrag:              {Czech: "Tažení vedle prostředního úchytu podél hrany nebo Alt + tažení úchytu  ·  Zkosit výběr", English: "Drag beside an edge midpoint along the edge, or Alt + drag the handle  ·  Skew selection"},
	uiPropertyDuplicate:             {Czech: "Duplikovat výběr objektů", English: "Duplicate selected objects"},
	uiPropertyCropWheel:             {Czech: "Kolečko nad maskou  ·  Měnit měřítko v režimu Posun obsahu v masce", English: "Wheel over the mask  ·  Scale the image in Move image inside mask mode"},
	uiPropertySelectPages:           {Czech: "Shift+klik na miniaturu vybere rozsah. Ctrl+klik přidá nebo odebere jednotlivou stránku.", English: "Shift+click a thumbnail for a range. Ctrl+click to add or remove one page."},
	uiPropertyDeletePages:           {Czech: "Smazat stránky vybrané v panelu miniatur", English: "Delete pages selected in the thumbnail panel"},
	uiChoose:                        {Czech: "Vybrat…", English: "Choose…"},
	uiCertificatePassword:           {Czech: "Heslo k certifikátu", English: "Certificate password"},
	uiVisibleSignature:              {Czech: "Viditelný podpis v novém poli", English: "Visible signature in a new field"},
	uiSaveSignedPDF:                 {Czech: "Uložit podepsané PDF…", English: "Save signed PDF…"},
	uiVerifySignatureHelp:           {Czech: "Ověření zkontroluje podpisy v otevřeném PDF. Volitelně můžete přidat důvěryhodný kořenový certifikát.", English: "Verification checks the signatures in the open PDF. You can add a trusted root certificate."},
	uiExtraRootCertificate:          {Czech: "Doplňkový kořenový certifikát", English: "Optional root certificate"},
	uiProofProfile:                  {Czech: "Náhledový profil tisku", English: "Print proof profile"},
	uiProofProfileHelp:              {Czech: "Profil a tisková oblast určují simulaci separací na obrazovce.", English: "The profile and print area control the on-screen separation preview."},
	uiDefaultCMYK:                   {Czech: "Podle PDF / výchozí CMYK", English: "From PDF / default CMYK"},
	uiPrintArea:                     {Czech: "Tisková oblast", English: "Print area"},
	uiPagePlates:                    {Czech: "Tiskové desky na stránce", English: "Printing plates on this page"},
	uiPagePlatesHelp:                {Czech: "Přepínejte desky v náhledu. Kontrola změří skutečné pokrytí na vybraných stranách nebo v celém dokumentu.", English: "Toggle plates in the preview. The check measures actual ink coverage for selected pages or the entire document."},
	uiDisablePlates:                 {Czech: "Vypnout všechny", English: "Turn all off"},
	uiCheckDocument:                 {Czech: "Zkontrolovat celý dokument", English: "Check entire document"},
	uiCheckSelected:                 {Czech: "Zkontrolovat vybrané náhledy", English: "Check selected thumbnails"},
	uiConvertDocumentColors:         {Czech: "Převod barev aktuálního dokumentu", English: "Convert document colors"},
	uiConvertDocumentColorsHelp:     {Czech: "Zvolte barevný režim a potřebný profil ICC. Převod otevře novou kopii.", English: "Choose a color mode and ICC profile. Conversion opens a new copy."},
	uiBlackOnlyCMYK:                 {Czech: "Pouze K · CMYK C0 M0 Y0", English: "K only · CMYK C0 M0 Y0"},
	uiTargetCMYK:                    {Czech: "Cílový tiskový profil CMYK", English: "Target CMYK print profile"},
	uiConvertAndOpen:                {Czech: "Použít převod a vytvořit kopii…", English: "Apply conversion and create a copy…"},
	uiOCRPages:                      {Czech: "Strany pro OCR", English: "Pages for OCR"},
	uiOCRPagesHelp:                  {Czech: "OCR vyhledává text i v obrázcích a křivkách. Zvolte stránky nebo označte jejich náhledy.", English: "OCR recognizes text in images and outlines. Choose pages or select their thumbnails."},
	uiRecognitionLanguageHelp:       {Czech: "Zvolte jazyk podle textu na vybraných stránkách.", English: "Choose the language of the text on the selected pages."},
	uiUndoOCR:                       {Czech: "Vrátit OCR", English: "Undo OCR"},
	uiMergeSources:                  {Czech: "Zdroje ke sloučení", English: "Files to merge"},
	uiMergeSourcesHelp:              {Czech: "Přidejte soubory nebo vybrané stránky a upravte pořadí jejich vložení.", English: "Add files or selected pages and arrange them in the order to merge them."},
	uiAddFiles:                      {Czech: "Přidat PDF soubory…", English: "Add PDF files…"},
	uiAddOpenPDF:                    {Czech: "Přidat otevřené PDF", English: "Add open PDF"},
	uiAddSelectedPages:              {Czech: "Přidat výběr stran", English: "Add selection"},
	uiFilesToMerge:                  {Czech: "Soubory ke sloučení", English: "Files to merge"},
	uiMoveUp:                        {Czech: "Nahoru", English: "Up"},
	uiMoveDown:                      {Czech: "Dolů", English: "Down"},
	uiRemove:                        {Czech: "Odebrat", English: "Remove"},
	uiPagesToAdd:                    {Czech: "Strany k přidání", English: "Pages to add"},
	uiMergeRangeExample:             {Czech: "Všechny strany · např. 1, 3–5", English: "All pages · e.g. 1, 3–5"},
	uiMergeInputPassword:            {Czech: "Heslo k otevření vybraného souboru", English: "Password for the selected file"},
	uiInspectPageCount:              {Czech: "Načíst počet stran", English: "Read page count"},
	uiMergeOutput:                   {Czech: "Výstup", English: "Output"},
	uiMergeOutputHelp:               {Czech: "Sloučený dokument se uloží jako nový soubor.", English: "The merged document is saved as a new file."},
	uiSaveMerged:                    {Czech: "Uložit sloučené PDF…", English: "Save merged PDF…"},
	uiFinishEditBeforePageMove:     {Czech: "Před přesunem stránek dokončete nebo zrušte rozpracovanou úpravu.", English: "Finish or cancel the current edit before moving pages."},
	uiConfirmPageMove:              {Czech: "Opravdu přesunout vybrané stránky?\n\nPočet stran: %d\nNynější pozice: %s\nVýsledné pozice: %s", English: "Move the selected pages?\n\nPage count: %d\nCurrent positions: %s\nFinal positions: %s"},
	uiPageMoveUnchanged:            {Czech: "Strany už jsou na této pozici.", English: "The pages are already at this position."},
	uiMovePages:                     {Czech: "Přesun stránek", English: "Move pages"},
	uiMovePagesHelp:                 {Czech: "Strany přesuňte na cílovou pozici nebo tažením v panelu Náhledy.", English: "Move pages to a target position or drag them in the Thumbnails panel."},
	uiTargetPosition:                {Czech: "Cílová pozice", English: "Target position"},
	uiTargetPositionRange:           {Czech: "Cílová pozice (1–%d)", English: "Target position (1–%d)"},
	uiMove:                          {Czech: "Přesunout", English: "Move"},
	uiMoveBefore:                    {Czech: "Posunout před", English: "Move before"},
	uiMoveAfter:                     {Czech: "Posunout za", English: "Move after"},
	uiRotateAndDelete:               {Czech: "Otočení a odstranění", English: "Rotate and delete"},
	uiRotateAndDeleteHelp:           {Czech: "Otočení a odstranění se použijí na vybrané náhledy. Změny lze vrátit.", English: "Rotation and deletion apply to selected thumbnails. You can undo the changes."},
	uiDeleteSelection:               {Czech: "Smazat vybrané", English: "Delete selected"},
	uiUndoChange:                    {Czech: "Vrátit změnu", English: "Undo change"},
	uiSaveEditedCopy:                {Czech: "Uložit upravenou kopii…", English: "Save edited copy…"},
	uiDocumentText:                  {Czech: "Text v dokumentu", English: "Document text"},
	uiDocumentTextHelp:              {Czech: "Hledání prochází textovou vrstvu PDF včetně textu rozpoznaného nástrojem OCR.", English: "Search includes the PDF text layer and text recognized by OCR."},
	uiSearch:                        {Czech: "Hledat", English: "Search"},
	uiClear:                         {Czech: "Vymazat", English: "Clear"},
	uiPreviousMatch:                 {Czech: "Předchozí shoda", English: "Previous match"},
	uiNextMatch:                     {Czech: "Další shoda", English: "Next match"},
	uiSearchResults:                 {Czech: "Výsledky hledání", English: "Search results"},
	uiObjectSelectionHelp:           {Czech: "V režimu šipky posunou klávesy se šipkami výběr o 1 bod. Vybraný objekt můžete také táhnout nebo při tažení podržet Alt. Laso uzavřete Enterem nebo kliknutím na první bod.", English: "In pointer mode, the arrow keys move the selection by 1 point. You can also drag a selected object or hold Alt while dragging. Close the lasso with Enter or by clicking its first point."},
	uiSelectByClick:                 {Czech: "Výběr kliknutím (V)", English: "Click selection (V)"},
	uiRectangleSelection:            {Czech: "Obdélníkový výběr (M)", English: "Rectangle selection (M)"},
	uiPolygonLassoKey:               {Czech: "Mnohoúhelníkové laso (L)", English: "Polygon lasso (L)"},
	uiSelectPageObject:              {Czech: "Vyberte objekt na stránce.", English: "Select an object on the page."},
	uiObjectActions:                 {Czech: "Akce s objekty", English: "Object actions"},
	uiCropImage:                     {Czech: "Ořez", English: "Crop image"},
	uiConfirmImageCrop:              {Czech: "Potvrdit ořez", English: "Confirm crop"},
	uiCancelImageCrop:               {Czech: "Zrušit ořez", English: "Cancel crop"},
	uiCropImageHint:                 {Czech: "Výřez vyznačte tažením. Potvrďte Enterem nebo tlačítkem.", English: "Drag to mark the area to keep, then confirm or press Enter."},
	uiEditImageCropHint:             {Czech: "Výřez vyznačte v rámci celého obrázku.", English: "Draw a new crop within the full image."},
	uiCropMovePair:                  {Czech: "Přesunout masku i obrázek", English: "Move mask and image"},
	uiCropMoveMask:                  {Czech: "Přesunout jen ořezovou masku", English: "Move crop mask only"},
	uiCropMoveImage:                 {Czech: "Posun obsahu v masce", English: "Move image inside mask"},
	uiCropMoveHelp:                  {Czech: "Volba určuje, co se pohne při tažení uvnitř ořezové masky.", English: "Controls what moves when you drag inside the crop mask."},
	uiCropImageScale:                {Czech: "Měřítko obsahu %.0f %%", English: "Image scale %.0f %%"},
	uiCropZoomOut:                   {Czech: "Oddálit obsah masky od jejího středu", English: "Zoom out from the center of the crop mask"},
	uiCropZoomIn:                    {Czech: "Přiblížit obsah masky ke středu výřezu", English: "Zoom in on the center of the crop mask"},
	uiCropMoveImageHint:             {Czech: "Tažením posunete obrázek. Kolečkem nad maskou změníte jeho měřítko.", English: "Drag to move the image. Scroll over the mask to scale it."},
	uiResetImageCrop:                {Czech: "Obnovit ořez", English: "Reset crop"},
	uiChooseImageCrop:               {Czech: "Zvolte tvar, poměr stran nebo spusťte nástroj ořezu.", English: "Choose a shape or aspect ratio, or click the crop icon to start."},
	uiCropAspectRatio:               {Czech: "Poměr stran", English: "Aspect ratio"},
	uiCropFreeRatio:                 {Czech: "Volný", English: "Free"},
	uiCropSquareRatio:               {Czech: "1 : 1 · Čtverec", English: "1 : 1 · Square"},
	uiCropRectangle:                 {Czech: "Obdélník", English: "Rectangle"},
	uiCropSquare:                    {Czech: "Čtverec", English: "Square"},
	uiCropOval:                      {Czech: "Ovál", English: "Oval"},
	uiCropCircle:                    {Czech: "Kruh", English: "Circle"},
	uiObjectActionsHelp:             {Czech: "Akce pracují s aktuálním výběrem. Změny lze vrátit klávesami Ctrl + Z.", English: "Actions apply to the current selection. Press Ctrl + Z to undo changes."},
	uiGroupObjects:                  {Czech: "Seskupit objekty", English: "Group objects"},
	uiGroupObjectsHelp:              {Czech: "Seskupí vybrané objekty na původním místě (Ctrl+G).", English: "Groups selected objects in place (Ctrl+G)."},
	uiObjectOrderBoundary:           {Czech: "V tomto směru už objekt nelze posunout v pořadí vykreslení.", English: "The object cannot move any further in that direction in the stacking order."},
	uiObjectToBackHelp:              {Czech: "Posune výběr za ostatní objekty v dosažitelné části pořadí vykreslení. Respektuje hranice vrstev a zámky.", English: "Moves the selection behind the other objects in its reachable stacking range. Respects layer boundaries and locks."},
	uiObjectToFrontHelp:             {Czech: "Posune výběr před ostatní objekty v dosažitelné části pořadí vykreslení. Respektuje hranice vrstev a zámky.", English: "Moves the selection ahead of the other objects in its reachable stacking range. Respects layer boundaries and locks."},
	uiObjectToBack:                  {Czech: "Přesunout do pozadí", English: "Send to back"},
	uiObjectToFront:                 {Czech: "Přesunout do popředí", English: "Bring to front"},
	uiUngroupObjectsHelp:            {Czech: "Rozdělí vybranou skupinu o jednu úroveň (Ctrl+U).", English: "Ungroups one level of the selected group (Ctrl+U)."},
	uiRenameObjectGroup:             {Czech: "Přejmenovat skupinu", English: "Rename group"},
	uiInsertIntoGroupAbove:          {Czech: "Vložit do skupiny nad objektem", English: "Add to group above"},
	uiInsertIntoGroupBelow:          {Czech: "Vložit do skupiny pod objektem", English: "Add to group below"},
	uiExtractGroupMember:            {Czech: "Vyjmout ze skupiny", English: "Extract from group"},
	uiDeleteObjectGroup:             {Czech: "Smazat skupinu", English: "Delete group"},
	uiRenameObjectGroupHint:         {Czech: "Prázdné pole obnoví výchozí název.", English: "Leave blank to restore the default name."},
	uiUngroupObjects:                {Czech: "Rozdělit skupinu", English: "Ungroup objects"},
	uiObjectOrderFront:              {Czech: "O úroveň výš", English: "Bring up one level"},
	uiObjectOrderBack:               {Czech: "O úroveň níž", English: "Send down one level"},
	uiObjectOrderFrontHelp:          {Czech: "Posune výběr před sousední objekt v pořadí vykreslení. Poloha na stránce se nemění.", English: "Moves the selection ahead of the adjacent object in the stacking order. Its position on the page stays the same."},
	uiObjectOrderBackHelp:           {Czech: "Posune výběr za sousední objekt v pořadí vykreslení. Poloha na stránce se nemění.", English: "Moves the selection behind the adjacent object in the stacking order. Its position on the page stays the same."},
	uiFlipObjectHorizontal:          {Czech: "Zrcadlit vodorovně", English: "Flip horizontally"},
	uiFlipObjectVertical:            {Czech: "Zrcadlit svisle", English: "Flip vertically"},
	uiFlipObjectHorizontalHelp:      {Czech: "Prohodí levou a pravou stranu vybraných objektů kolem společného středu.", English: "Swaps the left and right sides of the selected objects around their common center."},
	uiFlipObjectVerticalHelp:        {Czech: "Prohodí horní a dolní stranu vybraných objektů kolem společného středu.", English: "Swaps the top and bottom sides of the selected objects around their common center."},
	uiObjectCopyKey:                 {Czech: "Kopírovat · Ctrl+C", English: "Copy · Ctrl+C"},
	uiObjectPasteKey:                {Czech: "Vložit · Ctrl+V", English: "Paste · Ctrl+V"},
	uiObjectDuplicateKey:            {Czech: "Duplikovat · Ctrl+D", English: "Duplicate · Ctrl+D"},
	uiObjectRemoveKey:               {Czech: "Smazat · Delete", English: "Delete · Delete"},
	uiObjectUndoKey:                 {Czech: "Vrátit změnu · Ctrl+Z", English: "Undo change · Ctrl+Z"},
	uiRecentFiles:                   {Czech: "Nedávné soubory", English: "Recent files"},
	uiShowMore:                      {Czech: "Zobrazit více", English: "Show more"},
	uiShowFewer:                     {Czech: "Zobrazit méně", English: "Show fewer"},
	uiNoRecentPDFs:                  {Czech: "Zatím tu nejsou žádná nedávná PDF.", English: "There are no recent PDFs yet."},
	uiRecentPDFList:                 {Czech: "Nedávno otevřené soubory PDF", English: "Recently opened PDFs"},
	uiSplitSeparate:                 {Czech: "Každou stránku samostatně", English: "One PDF per page"},
	uiSplitCombined:                 {Czech: "Vybrané stránky do jednoho PDF", English: "Selected pages in one PDF"},
	uiSplitSaveOne:                  {Czech: "Uložit do jednoho PDF…", English: "Save as one PDF…"},
	uiSplitCombinedHelp:             {Czech: "Zvolte název souboru. Vybrané stránky se uloží v pořadí podle dokumentu.", English: "Choose a filename. Selected pages are saved in document order."},
	uiSplitPages:                    {Czech: "Strany k rozdělení", English: "Pages to split"},
	uiSplitPagesHelp:                {Czech: "Vyberte stránky a uložte je jednotlivě nebo společně do jednoho PDF.", English: "Select pages and save them separately or together in one PDF."},
	uiSplitNames:                    {Czech: "Názvy výstupů (volitelné)", English: "Output names (optional)"},
	uiSplitNamesHelp:                {Czech: "Jeden název na řádek, případně zadejte oddělovač. Prázdný seznam ponechá číslování.", English: "Enter one name per line or specify a separator. Leave the list blank to keep numbered names."},
	uiSplitSeparator:                {Czech: "Oddělovač (volitelný)", English: "Separator (optional)"},
	uiSplitSeparatorExample:         {Czech: "Např. ; nebo |", English: "e.g. ; or |"},
	uiSplitImport:                   {Czech: "Načíst seznam…", English: "Import list…"},
	uiSplitImportHelp:               {Czech: "TXT načte jako text. Z CSV se použije první sloupec, z XLSX první sloupec prvního listu.", English: "TXT is loaded as text. CSV uses the first column and XLSX uses the first column of the first sheet."},
	uiSplitImportFiles:              {Czech: "Seznamy názvů (*.txt, *.csv, *.xlsx)", English: "Name lists (*.txt, *.csv, *.xlsx)"},
	uiSplitImportDone:               {Czech: "Seznam názvů byl načten. Před rozdělením jej můžeš upravit.", English: "The name list was imported. You can edit it before splitting."},
	uiSplitNamesCount:               {Czech: "Počet názvů (%d) musí odpovídat počtu vybraných stran (%d).", English: "The number of names (%d) must match the selected pages (%d)."},
	uiSplitNamesEmptyEntry:          {Czech: "Mezi oddělovači chybí název souboru.", English: "A filename is missing between separators."},
	uiSplitToFolder:                 {Czech: "Vybrat složku a rozdělit PDF…", English: "Choose folder and split PDF…"},
	uiSplitFolderTitle:             {Czech: "Vyberte složku pro rozdělené PDF", English: "Choose a folder for the split PDFs"},
	uiSplitFolderUnavailable:       {Czech: "Výběr složky se nepodařilo otevřít.", English: "The folder picker could not be opened."},
	uiTextSelection:                 {Czech: "Výběr textu", English: "Text selection"},
	uiTextSelectionHelp:             {Czech: "V režimu šipky posunou klávesy se šipkami vybraný text o 1 bod. Při psaní pohybují kurzorem.", English: "In pointer mode, the arrow keys move selected text by 1 point. While editing, they move the text cursor."},
	uiMixedTypography:               {Czech: "Smíšené", English: "Mixed"},
	uiTextCursorSelection:           {Czech: "Textový kurzor (T)", English: "Text cursor (T)"},
	uiTextRectangleSelection:        {Czech: "Výběr obdélníkem (M)", English: "Rectangle selection (M)"},
	uiTextLassoSelection:            {Czech: "Výběr lasem (L)", English: "Lasso selection (L)"},
	uiTextParagraphFrame:            {Czech: "Odstavcový textový rámec · vytvořit tažením", English: "Paragraph text frame · drag to create"},
	uiNewTextFrameHint:              {Czech: "Pište do rámce. Text potvrdíte kliknutím mimo rámec nebo stiskem Ctrl+Enter.", English: "Type in the frame. Click outside the frame or press Ctrl+Enter to apply the text."},
	uiNewPointTextHint:              {Czech: "Pište od zvoleného místa. Text potvrdíte kliknutím mimo něj nebo stiskem Ctrl+Enter.", English: "Type at the chosen position. Click outside the text or press Ctrl+Enter to apply it."},
	uiHideSelectionHelp:             {Czech: "Skrýt nápovědu k výběru", English: "Hide selection help"},
	uiTextFormat:                    {Czech: "Typografie", English: "Typography"},
	uiTextFormatHelp:                {Czech: "Změny se projeví ve výběru přímo v PDF. Proklad je mezera mezi znaky, řádkování určuje vzdálenost mezi řádky.", English: "Changes appear in the selection in the PDF. Tracking is the space between characters. Line spacing sets the space between lines."},
	uiFont:                          {Czech: "Písmo", English: "Font"},
	uiFontSize:                      {Czech: "Velikost (pt)", English: "Size (pt)"},
	uiSmallerType:                   {Czech: "Zmenšit na předchozí typografickou velikost", English: "Decrease to the previous type size"},
	uiLargerType:                    {Czech: "Zvětšit na následující typografickou velikost", English: "Increase to the next type size"},
	uiTypeSizes:                     {Czech: "Typografické velikosti v bodech", English: "Type sizes in points"},
	uiRegular:                       {Czech: "Běžný řez (Regular)", English: "Regular"},
	uiBold:                          {Czech: "Tučné", English: "Bold"},
	uiItalic:                        {Czech: "Kurzíva", English: "Italic"},
	uiUnderline:                     {Czech: "Podtržené", English: "Underline"},
	uiAlignCenter:                   {Czech: "Zarovnat na střed", English: "Center"},
	uiJustify:                       {Czech: "Zarovnat do bloku", English: "Justify"},
	uiTextWidth:                     {Czech: "Šířka (pt)", English: "Width (pt)"},
	uiLineSpacing:                   {Czech: "Řádkování (×)", English: "Leading (×)"},
	uiTracking:                      {Czech: "Proklad (pt)", English: "Tracking (pt)"},
	uiTextWidthHelp:                 {Czech: "Šířka textového bloku v bodech. Automatická šířka zachová původní řádky.", English: "Text block width in points. Automatic width keeps the original lines."},
	uiLineSpacingHelp:               {Czech: "Vzdálenost mezi účařími řádků jako násobek velikosti písma.", English: "Distance between baselines as a multiple of the font size."},
	uiTrackingHelp:                  {Czech: "Přídavná mezera mezi písmeny v bodech. Záporná hodnota písmena přiblíží.", English: "Extra spacing between letters in points. Negative values bring letters closer together."},
	uiCopyText:                      {Czech: "Kopírovat text", English: "Copy text"},
	uiUndoTextEdit:                  {Czech: "Vrátit úpravu", English: "Undo edit"},
	uiOCRSelection:                  {Czech: "OCR výběru", English: "OCR selection"},
	uiWarnFlattenedText:             {Czech: "Pozor: text ve zploštěném PDF nepůjde označit.", English: "Text in the flattened PDF cannot be selected."},
	uiWarnFlattenedTransparency:     {Czech: "Pozor: průhlednost se při exportu zploští.", English: "Transparency will be flattened during export."},
	uiEmptyPageRange:                {Czech: "Zadejte výběr stran, například 1, 3–5, 8.", English: "Enter a page range, for example 1, 3–5, 8."},
	uiInvalidPageRange:              {Czech: "Neplatná strana nebo rozsah %q. Zadejte strany od 1 do %d.", English: "Invalid page or range %q. Enter pages from 1 to %d."},
	uiSelectCMYKFile:                {Czech: "Vyberte soubor s výstupním profilem CMYK ICC nebo ICM.", English: "Choose a CMYK output profile file in ICC or ICM format."},
	uiSelectExportSettings:          {Czech: "Vyberte strany k exportu, úpravu nebo výstupní profil.", English: "Choose pages to export, a conversion option, or an output profile."},
	uiSelectCertificate:             {Czech: "Vyberte osobní certifikát.", English: "Choose a personal certificate."},
	uiInvalidTextMetrics:            {Czech: "Zkontrolujte velikost písma, šířku rámečku a řádkování.", English: "Check the font size, frame width, and line spacing."},
	uiSelectValidFile:               {Czech: "Vyberte soubor s platnou cestou.", English: "Choose a file with a valid path."},
	uiSelectExistingFolder:          {Czech: "Vyberte existující složku v souborovém systému.", English: "Choose an existing folder."},
	uiTextSelectionInstructions: {
		Czech:   "Základní výběr\nT · Kliknutím do textu otevřete editaci. Tažením v textu označíte znaky. Kliknutím na volné místo stránky vložíte bodový text.\nM · Tažením vymezíte obdélník.\nL · Laso vybírá prvky celé uvnitř. Druhým stiskem L zapnete křížový výběr otevřenou čárou. V těchto režimech kliknutí kolečkem kreslí druhý typ výběru. Enter nebo dvojklik výběr dokončí.\nV · Kliknutím vyberete stávající odstavec.\nRámec · Tažením na stránce vytvoříte nový odstavec.\n\nRozšířený výběr\nShift přidává, Ctrl přepíná označení a Shift+Ctrl odebírá.\nAlt + tažení přesune vybraný text po stránce.\nObdélník tažený doleva vybírá i protnuté prvky. Tažený doprava vybírá jen prvky celé uvnitř.",
		English: "Basic selection\nT · Click existing text to edit it. Drag across text to select characters. Click a blank area on the page to insert point text.\nM · Drag to draw a rectangle.\nL · Lasso selects fully enclosed items. Press L again for an open Crossing Selection. Middle clicks draw the alternate selection. Enter or double-click finishes the selection.\nV · Click to select an existing paragraph.\nFrame · Drag on the page to create a new paragraph.\n\nExtended selection\nShift adds to the selection, Ctrl toggles items, and Shift+Ctrl removes items.\nAlt-drag moves the selected text on the page.\nDrag a rectangle left to select intersecting items. Drag right to select fully enclosed items.",
	},
}

var exportPresetMessages = map[string]struct{ name, description uiMessage }{
	"":              {name: uiPresetManualName, description: uiPresetManualDescription},
	"print":         {name: uiPresetPrintName, description: uiPresetPrintDescription},
	"press":         {name: uiPresetPressName, description: uiPresetPressDescription},
	"digital-small": {name: uiPresetDigitalSmallName, description: uiPresetDigitalSmallDescription},
	"digital-high":  {name: uiPresetDigitalHighName, description: uiPresetDigitalHighDescription},
	"export":        {name: uiPresetExportName, description: uiPresetExportDescription},
	"flatten":       {name: uiPresetFlattenName, description: uiPresetFlattenDescription},
	"pdfx-1a":       {name: uiPresetPdfx1AName, description: uiPresetPdfx1ADescription},
	"pdfx-3":        {name: uiPresetPdfx3Name, description: uiPresetPdfx3Description},
	"pdfx-4":        {name: uiPresetPdfx4Name, description: uiPresetPdfx4Description},
}
