package md

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/open-cli-collective/atlassian-go/adf"
)

// FromADF converts an ADF JSON string to markdown.
// This is the inverse of ToADF: it walks the ADF document tree
// and renders each node as the corresponding markdown syntax.
// Panels and extensions render as bracket macros; everything else
// renders through adf.MarkdownRenderer.
func FromADF(adfJSON string) (string, error) {
	if adfJSON == "" {
		return "", nil
	}

	var doc adf.Document
	if err := json.Unmarshal([]byte(adfJSON), &doc); err != nil {
		return "", fmt.Errorf("parsing ADF JSON: %w", err)
	}

	return adf.MarkdownRenderer{Block: renderMacroBlock}.Render(&doc), nil
}

// renderMacroBlock renders the ADF blocks that have a bracket macro form.
func renderMacroBlock(node *adf.Node, renderBlocks func([]*adf.Node) string) (string, bool) {
	var sb strings.Builder
	switch node.Type {
	case "panel":
		renderPanel(&sb, node, renderBlocks)
	case "extension":
		renderExtension(&sb, node)
	case "bodiedExtension":
		renderBodiedExtension(&sb, node, renderBlocks)
	default:
		return "", false
	}
	return strings.TrimSuffix(sb.String(), "\n"), true
}

// renderPanel converts ADF panel nodes to bracket macro syntax.
// Panel types: info, note, warning, tip, error → [INFO], [NOTE], etc.
func renderPanel(sb *strings.Builder, node *adf.Node, renderBlocks func([]*adf.Node) string) {
	panelType := "info"
	if pt, ok := node.Attrs["panelType"]; ok {
		if s, ok := pt.(string); ok {
			panelType = s
		}
	}

	macroName := panelTypeToMacroName(panelType)

	body := strings.TrimRight(renderBlocks(node.Content), "\n")

	sb.WriteString("[")
	sb.WriteString(macroName)
	sb.WriteString("]\n")
	if body != "" {
		sb.WriteString(body)
		sb.WriteString("\n")
	}
	sb.WriteString("[/")
	sb.WriteString(macroName)
	sb.WriteString("]\n")
}

// panelTypeToMacroName maps ADF panelType to bracket macro name.
func panelTypeToMacroName(panelType string) string {
	switch panelType {
	case "info":
		return "INFO"
	case "note":
		return "NOTE"
	case "warning":
		return "WARNING"
	case "tip":
		return "TIP"
	case "error":
		return "WARNING"
	default:
		return "INFO"
	}
}

// renderExtension converts bodyless ADF extension nodes (e.g., TOC) to bracket syntax.
func renderExtension(sb *strings.Builder, node *adf.Node) {
	key := ""
	if k, ok := node.Attrs["extensionKey"]; ok {
		if s, ok := k.(string); ok {
			key = s
		}
	}

	if key == "" {
		return
	}

	macroName := strings.ToUpper(key)
	params := extractExtensionParams(node)

	sb.WriteString("[")
	sb.WriteString(macroName)
	sb.WriteString(params)
	sb.WriteString("]\n")
}

// renderBodiedExtension converts bodied ADF extension nodes (e.g., EXPAND) to bracket syntax.
func renderBodiedExtension(sb *strings.Builder, node *adf.Node, renderBlocks func([]*adf.Node) string) {
	key := ""
	if k, ok := node.Attrs["extensionKey"]; ok {
		if s, ok := k.(string); ok {
			key = s
		}
	}

	if key == "" {
		if len(node.Content) > 0 {
			sb.WriteString(renderBlocks(node.Content))
		}
		return
	}

	macroName := strings.ToUpper(key)
	params := extractExtensionParams(node)

	body := strings.TrimRight(renderBlocks(node.Content), "\n")

	sb.WriteString("[")
	sb.WriteString(macroName)
	sb.WriteString(params)
	sb.WriteString("]\n")
	if body != "" {
		sb.WriteString(body)
		sb.WriteString("\n")
	}
	sb.WriteString("[/")
	sb.WriteString(macroName)
	sb.WriteString("]\n")
}

// extractExtensionParams builds a bracket-macro parameter string from extension attrs.
func extractExtensionParams(node *adf.Node) string {
	params, ok := node.Attrs["parameters"]
	if !ok {
		return ""
	}

	paramMap, ok := params.(map[string]any)
	if !ok {
		return ""
	}

	// Build "macroParams" structure: each param is {value: "..."}.
	var parts []string
	for name, entry := range paramMap {
		if name == "macroMetadata" {
			continue
		}
		if m, ok := entry.(map[string]any); ok {
			if v, ok := m["value"]; ok {
				parts = append(parts, fmt.Sprintf("%s=%v", name, v))
			}
		}
	}

	if len(parts) == 0 {
		return ""
	}
	return " " + strings.Join(parts, " ")
}
