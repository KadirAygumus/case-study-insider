// Package tools has everything the model can do, one file for each tool. None of
// them sends, approves or changes anything.
package tools

// Tool describes one tool to the model. Schema is the JSON Schema of its input.
type Tool struct {
	Name        string
	Description string
	Schema      map[string]any
	// WritesTexts means that the marketer can watch while its input is written.
	WritesTexts bool
}

// All is what the model gets. A new tool also needs a line in Run.
var All = []Tool{countPeopleTool, askMarketerTool, proposeCampaignTool, rewriteMessagesTool}
