package karaoke_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	karaoke "github.com/beamfall/plugin-karaoke"
	sdk "github.com/beamfall/plugin-sdk"
)

// TestBundlePlayerSpecs pins the Player Specs the bundle declares
// (ADR-0246) and requires them to validate with no diagnostics at all,
// warnings included, against the bundle's own kinds, classes and actions.
func TestBundlePlayerSpecs(t *testing.T) {
	b := karaoke.Bundle()
	ctx := sdk.PlayerSpecContext{MediaClasses: b.MediaClasses}
	for _, kind := range b.EntityKinds {
		ctx.EntityKinds = append(ctx.EntityKinds, kind.Name)
	}
	for _, action := range b.Actions {
		ctx.Actions = append(ctx.Actions, action.ID)
	}
	raws := make([]json.RawMessage, 0, len(b.PlayerSpecs))
	for _, spec := range b.PlayerSpecs {
		if spec.SchemaVersion != sdk.PlayerSpecSchemaVersion {
			t.Errorf("spec %q schemaVersion = %d, want %d", spec.ID, spec.SchemaVersion, sdk.PlayerSpecSchemaVersion)
		}
		if !slices.Contains(spec.RequiredCapabilities, "playerspec-option-key-tempo") {
			t.Errorf("spec %q requiredCapabilities = %v, want playerspec-option-key-tempo", spec.ID, spec.RequiredCapabilities)
		}
		raw, err := json.Marshal(spec)
		if err != nil {
			t.Fatalf("marshal spec %q: %v", spec.ID, err)
		}
		raws = append(raws, raw)
	}
	accepted, diags := sdk.ValidatePlayerSpecs(raws, ctx)
	if len(diags) != 0 {
		t.Fatalf("ValidatePlayerSpecs diagnostics = %+v, want none", diags)
	}
	if want := []string{"song-audio", "song-video"}; !reflect.DeepEqual(accepted, want) {
		t.Fatalf("accepted Player Specs = %v, want %v", accepted, want)
	}
}
