package entity

// SourceKind identifies the physical input family before a parser provider is
// selected. Provider names deliberately do not appear in this taxonomy.
type SourceKind string

const (
	SourceText     SourceKind = "text"
	SourceDocument SourceKind = "document"
	SourceImage    SourceKind = "image"
	SourceAudio    SourceKind = "audio"
	SourceVideo    SourceKind = "video"
)

// ParsePurpose describes the operation requested from a parser capability.
// A single provider may implement more than one purpose for the same input.
type ParsePurpose string

const (
	PurposeExtract         ParsePurpose = "extract"
	PurposeStructuredParse ParsePurpose = "structured_parse"
	PurposeOCR             ParsePurpose = "ocr"
	PurposeTranscribe      ParsePurpose = "transcribe"
	PurposeAudioEvent      ParsePurpose = "audio_event"
)
