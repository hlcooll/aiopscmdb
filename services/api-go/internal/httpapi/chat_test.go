package httpapi

import "testing"

func TestStripThinkBlocks(t *testing.T) {
	got := stripThinkBlocks("<think>hidden reasoning</think>\n\n最终回答")
	if got != "最终回答" {
		t.Fatalf("stripThinkBlocks() = %q, want %q", got, "最终回答")
	}
}

func TestIsModelIdentityQuestion(t *testing.T) {
	cases := []string{
		"你现在是什么模型",
		"你是谁",
		"which model are you",
	}
	for _, input := range cases {
		if !isModelIdentityQuestion(input) {
			t.Fatalf("isModelIdentityQuestion(%q) = false, want true", input)
		}
	}
}
