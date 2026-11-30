package parser

import (
	"fmt"
	"html"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aqcool/anydoc-go"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
)

func officeResult(parsed *anydoc.Result, maxAsset, maxAssets int64) (*knowledgebiz.DocumentParseResult, error) {
	if parsed == nil || parsed.Document == nil {
		return nil, fmt.Errorf("AnyDoc returned no Office document model")
	}
	document := parsed.Document
	result := &knowledgebiz.DocumentParseResult{
		Parser:   "anydoc-go",
		Format:   string(parsed.Format),
		Markdown: strings.TrimSpace(parsed.Markdown),
		Metadata: map[string]any{
			"block_count": len(document.Blocks),
			"note_count":  len(document.Notes),
			"asset_count": len(document.Assets),
		},
	}

	for index, block := range document.Blocks {
		content := strings.TrimSpace(renderBlock(block, 0))
		if content == "" {
			continue
		}
		kind, metadata := officeBlockMetadata(block)
		result.Blocks = append(result.Blocks, knowledgebiz.DocumentBlock{
			Kind:         kind,
			Content:      content,
			Locator:      map[string]any{"block": index},
			Metadata:     metadata,
			AssetIndexes: blockAssetIndexes(block),
		})
	}
	for index, note := range document.Notes {
		parts := make([]string, 0, len(note.Blocks))
		for _, block := range note.Blocks {
			if rendered := strings.TrimSpace(renderBlock(block, 0)); rendered != "" {
				parts = append(parts, rendered)
			}
		}
		if len(parts) == 0 {
			continue
		}
		result.Blocks = append(result.Blocks, knowledgebiz.DocumentBlock{
			Kind:    "note",
			Content: strings.Join(parts, "\n\n"),
			Locator: map[string]any{"note": index, "note_id": note.ID},
			Metadata: map[string]any{
				"note_kind": note.Kind,
			},
			AssetIndexes: blockListAssetIndexes(note.Blocks),
		})
	}

	totalAssetBytes := int64(0)
	for index, asset := range document.Assets {
		if int64(len(asset.Data)) > maxAsset {
			return nil, fmt.Errorf("parsed document asset %d exceeds %d bytes", asset.ID, maxAsset)
		}
		totalAssetBytes += int64(len(asset.Data))
		if totalAssetBytes > maxAssets {
			return nil, fmt.Errorf("parsed document assets exceed %d bytes", maxAssets)
		}
		if int(asset.ID) != index {
			return nil, fmt.Errorf("AnyDoc asset index %d has id %d", index, asset.ID)
		}
		name := strings.TrimSpace(filepath.Base(asset.OriginPart))
		if name == "" || name == "." {
			name = fmt.Sprintf("asset-%d.%s", asset.ID, mediaExtension(asset.MediaType))
		}
		result.Assets = append(result.Assets, knowledgebiz.DocumentAsset{
			Index:     int(asset.ID),
			Name:      name,
			MediaType: strings.TrimSpace(asset.MediaType),
			Origin:    strings.TrimSpace(asset.OriginPart),
			Content:   append([]byte(nil), asset.Data...),
		})
	}
	return result, nil
}

func officeBlockMetadata(block anydoc.Block) (string, map[string]any) {
	switch block.Kind {
	case "heading":
		metadata := map[string]any{}
		if block.Level != nil {
			metadata["level"] = *block.Level
		}
		if block.Anchor != nil {
			metadata["anchor"] = *block.Anchor
		}
		return "heading", metadata
	case "list":
		metadata := map[string]any{}
		if block.List != nil {
			metadata["marker"] = block.List.Marker
			metadata["ordered"] = block.List.Marker != "bullet"
			metadata["start"] = block.List.Start
		}
		return "list", metadata
	case "table":
		metadata := map[string]any{}
		if block.Table != nil {
			metadata["header_rows"] = block.Table.HeaderRows
			metadata["table_kind"] = block.Table.Kind
			metadata["rows"] = len(block.Table.Grid)
			metadata["columns"] = tableWidth(*block.Table)
			metadata["spans"] = tableSpans(*block.Table)
		}
		return "table", metadata
	case "blockQuote":
		return "quote", map[string]any{}
	case "codeBlock":
		metadata := map[string]any{}
		if block.Lang != nil {
			metadata["language"] = *block.Lang
		}
		return "code", metadata
	case "math":
		return "math", map[string]any{"display": true}
	case "rule":
		return "rule", map[string]any{}
	default:
		return block.Kind, map[string]any{}
	}
}

func renderBlock(block anydoc.Block, depth int) string {
	switch block.Kind {
	case "heading":
		level := uint32(1)
		if block.Level != nil {
			level = min(max(*block.Level, 1), 6)
		}
		return strings.Repeat("#", int(level)) + " " + renderInlines(block.Content)
	case "paragraph":
		return renderInlines(block.Content)
	case "list":
		if block.List != nil {
			return renderList(*block.List, depth)
		}
	case "table":
		if block.Table != nil {
			return renderTable(*block.Table)
		}
	case "blockQuote":
		parts := make([]string, 0, len(block.Blocks))
		for _, child := range block.Blocks {
			lines := strings.Split(renderBlock(child, depth+1), "\n")
			for index := range lines {
				lines[index] = "> " + lines[index]
			}
			parts = append(parts, strings.Join(lines, "\n"))
		}
		return strings.Join(parts, "\n>\n")
	case "codeBlock":
		language := ""
		if block.Lang != nil {
			language = *block.Lang
		}
		text := value(block.Text)
		fence := "```"
		if strings.Contains(text, fence) {
			fence = "````"
		}
		return fence + language + "\n" + text + "\n" + fence
	case "rule":
		return "---"
	case "math":
		return "$$\n" + value(block.Text) + "\n$$"
	}
	return ""
}

func renderInlines(inlines []anydoc.Inline) string {
	var output strings.Builder
	for _, inline := range inlines {
		switch inline.Kind {
		case "text":
			output.WriteString(renderStyledText(value(inline.Text), inline.Style))
		case "link":
			label := renderInlines(inline.Content)
			target := ""
			if inline.Target != nil {
				target = inline.Target.Value
				if inline.Target.Kind == "anchor" {
					target = "#" + target
				}
			}
			output.WriteString("[" + label + "](" + strings.ReplaceAll(target, ")", "\\)") + ")")
		case "image":
			alt := strings.ReplaceAll(value(inline.Alt), "]", "\\]")
			if inline.Source == nil {
				output.WriteString(alt)
				continue
			}
			switch inline.Source.Kind {
			case "external":
				output.WriteString("![" + alt + "](" + value(inline.Source.URL) + ")")
			case "asset":
				if inline.Source.AssetID != nil {
					output.WriteString(fmt.Sprintf("![%s](artifact://%d)", alt, *inline.Source.AssetID))
				}
			default:
				output.WriteString(alt)
			}
		case "anchor":
			if inline.Anchor != nil {
				output.WriteString(`<a id="` + html.EscapeString(*inline.Anchor) + `"></a>`)
			}
		case "noteRef":
			if inline.NoteID != nil {
				output.WriteString("[^" + *inline.NoteID + "]")
			}
		case "lineBreak":
			output.WriteByte('\n')
		case "math":
			output.WriteString("$" + value(inline.Text) + "$")
		case "checkbox":
			if inline.Checked != nil && *inline.Checked {
				output.WriteString("[x]")
			} else {
				output.WriteString("[ ]")
			}
		}
	}
	return output.String()
}

func renderStyledText(text string, style *anydoc.Style) string {
	if style == nil {
		return text
	}
	if style.Code {
		fence := "`"
		if strings.Contains(text, fence) {
			fence = "``"
		}
		text = fence + text + fence
	}
	if style.Bold {
		text = "**" + text + "**"
	}
	if style.Italic {
		text = "*" + text + "*"
	}
	if style.Strike {
		text = "~~" + text + "~~"
	}
	return text
}

func renderList(list anydoc.List, depth int) string {
	lines := make([]string, 0, len(list.Items))
	for index, item := range list.Items {
		marker := "-"
		if item.MarkerLabel != nil && strings.TrimSpace(*item.MarkerLabel) != "" {
			marker = *item.MarkerLabel
		} else if list.Marker != "bullet" {
			marker = listMarker(list.Marker, uint64(list.Start)+uint64(index)) + "."
		}
		parts := make([]string, 0, len(item.Blocks))
		for _, block := range item.Blocks {
			parts = append(parts, renderBlock(block, depth+1))
		}
		indent := strings.Repeat("  ", depth)
		continuation := "\n" + indent + "  "
		lines = append(lines, indent+marker+" "+strings.ReplaceAll(strings.Join(parts, "\n"), "\n", continuation))
	}
	return strings.Join(lines, "\n")
}

func renderTable(table anydoc.Table) string {
	width := tableWidth(table)
	if width == 0 {
		return ""
	}
	rows := make([][]string, 0, len(table.Grid))
	for _, sourceRow := range table.Grid {
		row := make([]string, width)
		for column := 0; column < width && column < len(sourceRow); column++ {
			slot := sourceRow[column]
			if slot.Kind != "origin" || slot.Cell == nil {
				continue
			}
			parts := make([]string, 0, len(slot.Cell.Blocks))
			for _, block := range slot.Cell.Blocks {
				parts = append(parts, renderBlock(block, 0))
			}
			row[column] = strings.ReplaceAll(strings.ReplaceAll(strings.Join(parts, " "), "|", "\\|"), "\n", "<br>")
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		rows = append(rows, make([]string, width))
	}
	headerRows := max(1, min(int(table.HeaderRows), len(rows)))
	output := make([]string, 0, len(rows)+1)
	for index, row := range rows {
		output = append(output, "| "+strings.Join(row, " | ")+" |")
		if index+1 == headerRows {
			output = append(output, "| "+strings.Join(repeat("---", width), " | ")+" |")
		}
	}
	return strings.Join(output, "\n")
}

func tableWidth(table anydoc.Table) int {
	width := 0
	for _, row := range table.Grid {
		width = max(width, len(row))
	}
	return width
}

func tableSpans(table anydoc.Table) []map[string]any {
	spans := make([]map[string]any, 0)
	for row, slots := range table.Grid {
		for column, slot := range slots {
			if slot.Kind == "origin" && slot.Cell != nil && (slot.Cell.RowSpan > 1 || slot.Cell.ColSpan > 1) {
				spans = append(spans, map[string]any{
					"row": row, "column": column,
					"row_span": slot.Cell.RowSpan, "column_span": slot.Cell.ColSpan,
				})
			}
		}
	}
	return spans
}

func blockAssetIndexes(block anydoc.Block) []int {
	ids := block.AssetIDs()
	result := make([]int, 0, len(ids))
	for _, id := range ids {
		result = append(result, int(id))
	}
	sort.Ints(result)
	return result
}

func blockListAssetIndexes(blocks []anydoc.Block) []int {
	seen := map[int]struct{}{}
	for _, block := range blocks {
		for _, id := range blockAssetIndexes(block) {
			seen[id] = struct{}{}
		}
	}
	result := make([]int, 0, len(seen))
	for id := range seen {
		result = append(result, id)
	}
	sort.Ints(result)
	return result
}

func listMarker(kind string, value uint64) string {
	if value == 0 {
		return "0"
	}
	switch kind {
	case "lowerAlpha":
		return alphaMarker(value)
	case "upperAlpha":
		return strings.ToUpper(alphaMarker(value))
	case "lowerRoman":
		return romanMarker(value)
	case "upperRoman":
		return strings.ToUpper(romanMarker(value))
	default:
		return fmt.Sprintf("%d", value)
	}
}

func alphaMarker(value uint64) string {
	var result []byte
	for value > 0 {
		value--
		result = append(result, byte('a'+value%26))
		value /= 26
	}
	for left, right := 0, len(result)-1; left < right; left, right = left+1, right-1 {
		result[left], result[right] = result[right], result[left]
	}
	return string(result)
}

func romanMarker(value uint64) string {
	if value == 0 || value > 3999 {
		return fmt.Sprintf("%d", value)
	}
	numerals := []struct {
		value uint64
		text  string
	}{{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"}}
	var result strings.Builder
	for _, numeral := range numerals {
		for value >= numeral.value {
			result.WriteString(numeral.text)
			value -= numeral.value
		}
	}
	return result.String()
}

func repeat(value string, count int) []string {
	result := make([]string, count)
	for index := range result {
		result[index] = value
	}
	return result
}

func value[T ~string](pointer *T) string {
	if pointer == nil {
		return ""
	}
	return string(*pointer)
}

func mediaExtension(mediaType string) string {
	switch strings.ToLower(mediaType) {
	case "image/jpeg":
		return "jpg"
	case "image/gif":
		return "gif"
	case "image/webp":
		return "webp"
	case "image/svg+xml":
		return "svg"
	case "image/tiff":
		return "tiff"
	case "image/bmp":
		return "bmp"
	default:
		return "bin"
	}
}
