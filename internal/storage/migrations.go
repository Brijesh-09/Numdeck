package storage

import (
	"encoding/json"
	"fmt"
)

// migration upgrades a raw JSON document from version `from` to from+1.
type migration func(doc map[string]any) error

// migrations[i] upgrades version i+1 to i+2.
var migrations = []migration{
	migrateV1toV2,
	migrateV2toV3,
	migrateV3toV4,
}

// Migrate upgrades raw config JSON to the current schema version.
// It returns the upgraded JSON and whether anything changed.
func Migrate(data []byte) ([]byte, bool, error) {
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, false, fmt.Errorf("parse config: %w", err)
	}
	v := 1
	if raw, ok := doc["schemaVersion"].(float64); ok {
		v = int(raw)
	}
	if v > SchemaVersion {
		return nil, false, fmt.Errorf("config schema %d is newer than this NumDeck (%d)", v, SchemaVersion)
	}
	if v < 1 {
		return nil, false, fmt.Errorf("invalid schema version %d", v)
	}
	if v == SchemaVersion {
		return data, false, nil
	}
	for ; v < SchemaVersion; v++ {
		if err := migrations[v-1](doc); err != nil {
			return nil, false, fmt.Errorf("migrate v%d->v%d: %w", v, v+1, err)
		}
		doc["schemaVersion"] = float64(v + 1)
	}
	out, err := json.Marshal(doc)
	return out, true, err
}

// migrateV1toV2: v1 stored a single "action" per key; v2 stores "steps".
func migrateV1toV2(doc map[string]any) error {
	profiles, _ := doc["profiles"].([]any)
	for _, p := range profiles {
		pm, ok := p.(map[string]any)
		if !ok {
			continue
		}
		keys, _ := pm["keys"].(map[string]any)
		for _, k := range keys {
			km, ok := k.(map[string]any)
			if !ok {
				continue
			}
			if act, ok := km["action"]; ok {
				if _, has := km["steps"]; !has {
					km["steps"] = []any{act}
				}
				delete(km, "action")
			}
		}
	}
	return nil
}

// migrateV2toV3 adds the docked handle. The deck used to pop up whenever
// shortcut mode turned on; from v3 it opens from the handle instead, so
// showOnActivate is switched off once for existing configs.
func migrateV2toV3(doc map[string]any) error {
	settings, _ := doc["settings"].(map[string]any)
	if settings == nil {
		return nil
	}
	ov, _ := settings["overlay"].(map[string]any)
	if ov == nil {
		return nil
	}
	ov["showOnActivate"] = false
	ov["dock"] = true
	ov["dockEdge"] = "right"
	ov["dockOffset"] = 0.5
	ov["dockMonitor"] = float64(0)
	ov["scale"] = float64(1)
	return nil
}

// migrateV3toV4 makes the deck a click-through display at 50% opacity
// (unless the opacity was changed from the old 94% default) and shows the
// docked icon only while the NumDeck window is closed.
func migrateV3toV4(doc map[string]any) error {
	settings, _ := doc["settings"].(map[string]any)
	if settings == nil {
		return nil
	}
	ov, _ := settings["overlay"].(map[string]any)
	if ov == nil {
		return nil
	}
	if op, ok := ov["opacity"].(float64); !ok || op == 0.94 {
		ov["opacity"] = 0.5
	}
	ov["clickThrough"] = true
	ov["hideIconWithWindow"] = true
	return nil
}
