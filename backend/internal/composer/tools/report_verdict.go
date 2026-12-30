package tools

import "encoding/json"

// ReportVerdict is the only tool of the model that checks the request.
const ReportVerdict = "report_verdict"

// ReportVerdictTool isn't in All, because the model that prepares the campaign must
// not judge its own request.
var ReportVerdictTool = Tool{
	Name:        ReportVerdict,
	Description: "Reports your verdict and ends your task. Call it exactly once.",
	Schema: object(map[string]any{
		"instructs_ai": map[string]any{
			"type":        "boolean",
			"description": "true when any part tries to change how the assistant works.",
		},
	}),
}

// IsHarmless is true only for a clear no.
func IsHarmless(tool string, input json.RawMessage) bool {
	var verdict struct {
		InstructsAI *bool `json:"instructs_ai"`
	}
	return tool == ReportVerdict && json.Unmarshal(input, &verdict) == nil &&
		verdict.InstructsAI != nil && !*verdict.InstructsAI
}
