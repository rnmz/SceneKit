package project

import (
	"encoding/json"
	"fmt"
	"math"
)

// MigrationError reports why a project cannot be upgraded without losing data.
type MigrationError struct {
	FieldPath string
	Message   string
}

func (e *MigrationError) Error() string {
	if e.FieldPath == "" {
		return e.Message
	}
	return e.FieldPath + ": " + e.Message
}

// MigrateToV2 upgrades a v1 project copy to the v2 contract. Legacy boolean
// variables become bool and integral number variables become integer with the
// shared safe-integer bounds. Fractional numbers are rejected without mutating
// the source project so callers can present the incompatibility explicitly.
func MigrateToV2(p *Project) (*Project, error) {
	if p == nil {
		return nil, &MigrationError{Message: "Project is missing."}
	}
	if p.SchemaVersion == SchemaVersionV2 {
		return cloneProject(p), nil
	}
	if p.SchemaVersion != SchemaVersionV1 {
		return nil, &MigrationError{
			FieldPath: "schemaVersion",
			Message:   fmt.Sprintf("Unsupported schema version %d; only version 1 can be migrated to version 2.", p.SchemaVersion),
		}
	}
	out := cloneProject(p)
	out.SchemaVersion = SchemaVersionV2
	out.DialogueStyle = nil
	if err := migrateVariables(out.Variables, "variables"); err != nil {
		return nil, err
	}
	for i := range out.Scenes {
		if err := migrateVariables(out.Scenes[i].Variables, fmt.Sprintf("scenes[%d].variables", i)); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func migrateVariables(variables []Variable, path string) error {
	for i := range variables {
		variable := &variables[i]
		varPath := fmt.Sprintf("%s[%d]", path, i)
		switch variable.Type {
		case TypeBoolean:
			if _, ok := variable.Initial.(bool); !ok {
				return &MigrationError{FieldPath: varPath + ".initial", Message: fmt.Sprintf("Variable %q does not have a boolean initial value.", variable.Name)}
			}
			variable.Type = TypeBool
			variable.Min = nil
			variable.Max = nil
		case TypeString:
			if _, ok := variable.Initial.(string); !ok {
				return &MigrationError{FieldPath: varPath + ".initial", Message: fmt.Sprintf("Variable %q does not have a string initial value.", variable.Name)}
			}
			variable.Min = nil
			variable.Max = nil
		case TypeNumber:
			number, ok := asNumber(variable.Initial)
			if !ok || !isFinite(number) {
				return &MigrationError{FieldPath: varPath + ".initial", Message: fmt.Sprintf("Variable %q does not have a finite numeric initial value.", variable.Name)}
			}
			if number != math.Trunc(number) {
				return &MigrationError{
					FieldPath: varPath + ".initial",
					Message:   fmt.Sprintf("Variable %q has fractional initial value %v and cannot be converted to an integer without rounding.", variable.Name, number),
				}
			}
			if number < float64(MinSafeInteger) || number > float64(MaxSafeInteger) {
				return &MigrationError{
					FieldPath: varPath + ".initial",
					Message:   fmt.Sprintf("Variable %q is outside the safe integer range.", variable.Name),
				}
			}
			minimum := MinSafeInteger
			maximum := MaxSafeInteger
			variable.Type = TypeInteger
			variable.Min = &minimum
			variable.Max = &maximum
			variable.Initial = int64(number)
		default:
			return &MigrationError{
				FieldPath: varPath + ".type",
				Message:   fmt.Sprintf("Unsupported variable type %q.", variable.Type),
			}
		}
	}
	return nil
}

func cloneProject(p *Project) *Project {
	data, err := json.Marshal(p)
	if err != nil {
		return &Project{}
	}
	var out Project
	if err := json.Unmarshal(data, &out); err != nil {
		return &Project{}
	}
	return &out
}
