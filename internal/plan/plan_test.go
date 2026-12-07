package plan

import (
	"reflect"
	"strings"
	"testing"

	"github.com/juanvs23/Keel-core/internal/manifest"
)

func comps() []manifest.Component {
	return []manifest.Component{
		{ID: "core", Name: "Core", Required: true},
		{ID: "voice", Name: "Voice", Options: []manifest.Option{
			{Key: "name", Type: "text", Default: ""},
			{Key: "humor", Type: "choice", Choices: []string{"low", "high"}, Default: "low"},
		}},
		{ID: "extra", Name: "Extra"},
	}
}

func TestRequiredComponentsAreAlwaysIn(t *testing.T) {
	p, err := Build(comps(), nil, nil)
	if err != nil || !reflect.DeepEqual(p.Components, []string{"core"}) || p.Options != nil {
		t.Fatalf("got %+v, %v", p, err)
	}
}

func TestOrderFollowsTheManifestsNotTheRequest(t *testing.T) {
	p, _ := Build(comps(), []string{"extra", "voice"}, nil)
	if !reflect.DeepEqual(p.Components, []string{"core", "voice", "extra"}) {
		t.Fatalf("got %v", p.Components)
	}
}

func TestOptionsStartAtDefaultsAndSetOverrides(t *testing.T) {
	p, err := Build(comps(), []string{"voice"}, map[string]string{"voice.name": "Jarvis"})
	want := map[string]string{"name": "Jarvis", "humor": "low"}
	if err != nil || !reflect.DeepEqual(p.Options["voice"], want) {
		t.Fatalf("got %+v, %v", p, err)
	}
}

func TestNothingIsGuessed(t *testing.T) {
	cases := map[string]struct {
		sel []string
		set map[string]string
		msg string
	}{
		"unknown component":      {[]string{"nope"}, nil, "unknown component"},
		"no dot":                 {[]string{"voice"}, map[string]string{"name": "x"}, "component.option"},
		"set on unknown":         {nil, map[string]string{"nope.k": "v"}, "unknown component"},
		"set on unselected":      {nil, map[string]string{"voice.name": "x"}, "not in the plan"},
		"unknown option":         {[]string{"voice"}, map[string]string{"voice.size": "x"}, "no option"},
		"choice outside choices": {[]string{"voice"}, map[string]string{"voice.humor": "mid"}, "not one of"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Build(comps(), c.sel, c.set); err == nil || !strings.Contains(err.Error(), c.msg) {
				t.Fatalf("got %v, want it to mention %q", err, c.msg)
			}
		})
	}
}
