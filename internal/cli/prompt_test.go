package cli

import (
	"strings"
	"testing"
)

func TestPromptBannerOnce(t *testing.T) {
	var out, errs strings.Builder
	if err := prompt(strings.NewReader("\ninvalid\nexit\n"), &out, &errs); err != nil {
		t.Fatal(err)
	}
	const hint = "Type help for commands.\n"
	if strings.Count(out.String(), hint) != 1 || !strings.HasSuffix(out.String(), hint+strings.Repeat("[perfkit]> ", 3)) || errs.Len() == 0 {
		t.Fatalf("output %q, errors %q", out.String(), errs.String())
	}
}
