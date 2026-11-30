package parser

// FileExtension represents a file extension type.
type FileExtension string

// Common file extensions.
const (
	FileExtensionPDF    FileExtension = "pdf"
	FileExtensionDoc    FileExtension = "doc"
	FileExtensionDocx   FileExtension = "docx"
	FileExtensionTxt    FileExtension = "txt"
	FileExtensionMd     FileExtension = "md"
	FileExtensionHtml   FileExtension = "html"
	FileExtensionJson   FileExtension = "json"
	FileExtensionCsv    FileExtension = "csv"
	FileExtensionXls    FileExtension = "xls"
	FileExtensionXlsx   FileExtension = "xlsx"
	FileExtensionPpt    FileExtension = "ppt"
	FileExtensionPptx   FileExtension = "pptx"
)

// ValidateFileExtension validates a file extension.
func ValidateFileExtension(ext string) (FileExtension, bool) {
	// Remove leading dot if present
	if len(ext) > 0 && ext[0] == '.' {
		ext = ext[1:]
	}

	switch FileExtension(ext) {
	case FileExtensionPDF, FileExtensionDoc, FileExtensionDocx,
		FileExtensionTxt, FileExtensionMd, FileExtensionHtml,
		FileExtensionJson, FileExtensionCsv, FileExtensionXls,
		FileExtensionXlsx, FileExtensionPpt, FileExtensionPptx:
		return FileExtension(ext), true
	default:
		return "", false
	}
}