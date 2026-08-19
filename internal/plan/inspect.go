package plan

import "strings"

type Summary struct {
	Chains []ChainSummary `json:"chains"`
}
type ChainSummary struct {
	Name      string         `json:"name"`
	Nodes     int            `json:"nodes"`
	Operators map[string]int `json:"operators"`
}

func Inspect(plan *Plan) Summary {
	result := Summary{}
	for name, chain := range plan.Chains {
		summary := ChainSummary{Name: name, Operators: make(map[string]int)}
		inspectNode(chain.Root, &summary)
		result.Chains = append(result.Chains, summary)
	}
	return result
}

func inspectNode(node *Node, summary *ChainSummary) {
	if node == nil {
		return
	}
	summary.Nodes++
	switch node.Kind {
	case KindNode:
		summary.Operators["NODE"]++
	case KindThen:
		summary.Operators["THEN"]++
	case KindWhen:
		summary.Operators["WHEN"]++
	case KindIf:
		summary.Operators["IF"]++
	case KindSwitch:
		summary.Operators["SWITCH"]++
	case KindFor:
		summary.Operators["FOR"]++
	}
	for _, child := range node.Children {
		inspectNode(child, summary)
	}
	for _, child := range node.Cases {
		inspectNode(child, summary)
	}
	inspectNode(node.Default, summary)
}

func (s Summary) String() string {
	var result strings.Builder
	for _, chain := range s.Chains {
		result.WriteString(chain.Name)
		result.WriteString(": ")
		result.WriteString("nodes=")
		result.WriteString(string(rune('0' + chain.Nodes)))
		result.WriteByte('\n')
	}
	return result.String()
}
