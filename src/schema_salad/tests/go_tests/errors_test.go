package salad

import (
	"strings"
	"testing"
)

var messages = map[string][]string{
	"test1.cwl":  {"invalid Workflow", "missing required field `inputs`", "missing required field `outputs`", "missing required field `steps`"},
	"test2.cwl":  {"xWorkflow`"},
	"test4.cwl":  {"the `outputs` field is not valid because:"},
	"test5.cwl":  {"the `steps` field is not valid because:", "Value is a int, but valid type for this field is an object"},
	"test6.cwl":  {"missing required field `class`"},
	"test7.cwl":  {"the `steps` field is not valid because:", "missing required field `run`"},
	"test8.cwl":  {"missing required field `run`", "contains undefined reference to"},
	"test9.cwl":  {"missing required field `run`", "the `scatterMethod` field is not valid because:"},
	"test10.cwl": {"missing required field `run`", "the `scatterMethod` field is not valid because:"},
	"test11.cwl": {"the `run` field is not valid because:", "blub.cwl`"},
	"test15.cwl": {"invalid field `invalid_field`", "invalid field `another_invalid_field`"},
}

func TestErrorMessages(t *testing.T) {
	for path, expected := range messages {
		_, err := LoadDocument(path)
		if err == nil {
			t.Errorf("%s: expected an error", path)
			continue
		}
		for _, message := range expected {
			if !strings.Contains(err.Error(), message) {
				t.Errorf("%s: expected %q in %v", path, message, err)
			}
		}
		if strings.Contains(err.Error(), "invalid ExpressionTool") && path != "test2.cwl" && path != "test6.cwl" {
			t.Errorf("%s: unrelated alternative reported: %v", path, err)
		}
	}
}
