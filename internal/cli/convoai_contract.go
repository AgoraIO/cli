package cli

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Keep the upstream snapshot unmodified. See convoai/SOURCE.md for provenance.
//
//go:embed convoai/openapi.json
var convoAISpec []byte

type convoAIParameter struct {
	Name        string         `json:"name"`
	In          string         `json:"in"`
	Required    bool           `json:"required"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"schema"`
	Ref         string         `json:"$ref"`
}

type convoAIMedia struct {
	Schema map[string]any `json:"schema"`
}
type convoAIContent struct {
	Required bool                    `json:"required"`
	Content  map[string]convoAIMedia `json:"content"`
}
type convoAIOperation struct {
	ID                        string                    `json:"operationId"`
	Summary                   string                    `json:"summary"`
	Parameters                []convoAIParameter        `json:"parameters"`
	RequestBody               *convoAIContent           `json:"requestBody"`
	Responses                 map[string]convoAIContent `json:"responses"`
	Path, Method, Group, Verb string
}
type convoAIContract struct {
	Operations []convoAIOperation
}

var convoAIContractOnce = sync.OnceValues(loadConvoAIContract)

func loadConvoAIContract() (*convoAIContract, error) {
	var doc struct {
		Paths      map[string]map[string]convoAIOperation `json:"paths"`
		Components struct {
			Parameters map[string]convoAIParameter `json:"parameters"`
		} `json:"components"`
	}
	if err := json.Unmarshal(convoAISpec, &doc); err != nil {
		return nil, err
	}
	contract := &convoAIContract{}
	for path, methods := range doc.Paths {
		for method, op := range methods {
			if op.ID == "" {
				continue
			}
			op.Path, op.Method = path, strings.ToUpper(method)
			for i, p := range op.Parameters {
				if p.Ref != "" {
					op.Parameters[i] = doc.Components.Parameters[strings.TrimPrefix(p.Ref, "#/components/parameters/")]
				}
			}
			parts := strings.Split(op.ID, "-")
			op.Verb = parts[0]
			if op.Verb == "retrieve" {
				op.Verb = "get"
			}
			switch {
			case strings.Contains(path, "/agents"):
				op.Group = "agent"
			case strings.Contains(path, "/sessions"):
				op.Group = "session"
			case strings.Contains(path, "/secrets"):
				op.Group = "secret"
			case strings.Contains(path, "/numbers"):
				op.Group = "number"
			case strings.Contains(path, "/campaigns"):
				op.Group = "campaign"
			}
			if op.ID == "get-session-history" {
				op.Verb = "history"
			}
			if strings.Contains(op.ID, "ephemeral") {
				op.Verb = "start-ephemeral"
			}
			if strings.Contains(op.ID, "secret-key") {
				op.Verb += "-key"
			}
			contract.Operations = append(contract.Operations, op)
		}
	}
	sort.Slice(contract.Operations, func(i, j int) bool { return contract.Operations[i].ID < contract.Operations[j].ID })
	return contract, nil
}

func convoAIInvalid(message string) error {
	return &cliError{Code: "CONVOAI_INVALID_CONFIG", Message: message}
}

func convoAIValidateSchema(schema map[string]any, value any) error {
	return convoAIValidateSchemaMode(schema, value, false)
}

func convoAIValidateSchemaMode(schema map[string]any, value any, strict bool) error {
	// Use a separate compiler per validation: Compiler is not concurrency-safe.
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	var raw any
	if err := json.Unmarshal(convoAISpec, &raw); err != nil {
		return err
	}
	if strict {
		convoAIStrictSchema(raw)
	}
	if err := compiler.AddResource("https://cli.agora.io/platform.json", raw); err != nil {
		return err
	}
	// References in the standalone schema still refer to the source document.
	encoded, err := json.Marshal(schema)
	if err != nil {
		return err
	}
	encoded = []byte(strings.ReplaceAll(string(encoded), `"#/components/`, `"https://cli.agora.io/platform.json#/components/`))
	var input any
	if err := json.Unmarshal(encoded, &input); err != nil {
		return err
	}
	if err := compiler.AddResource("https://cli.agora.io/input.json", input); err != nil {
		return err
	}
	compiled, err := compiler.Compile("https://cli.agora.io/input.json")
	if err != nil {
		return &cliError{Code: "CONVOAI_CONTRACT_ERROR", Message: "The bundled API schema could not be compiled; report this CLI version to the maintainer."}
	}
	if err := compiled.Validate(value); err != nil {
		// Validator messages can contain submitted secrets. Report schema locations,
		// never instance values or raw error text.
		var validation *jsonschema.ValidationError
		if errors.As(err, &validation) {
			for len(validation.Causes) > 0 {
				validation = validation.Causes[0]
			}
			location := strings.SplitN(validation.SchemaURL, "#", 2)
			rule := "request schema"
			if len(location) == 2 {
				rule = location[1]
			}
			return convoAIInvalid(fmt.Sprintf("Configuration does not match %s. Run `agora convoai schema` for the contract; check required fields, types and allowed values. Submitted values are omitted.", rule))
		}
		return convoAIInvalid("Configuration does not match the API schema.")
	}
	return nil
}

// Reject misspelled/legacy fields only in structured request objects; explicit
// additionalProperties (provider params, variables, JSON tool schemas) stays open.
func convoAIStrictSchema(value any) {
	switch v := value.(type) {
	case map[string]any:
		if _, ok := v["properties"]; ok {
			if _, set := v["additionalProperties"]; !set {
				v["additionalProperties"] = false
			}
		}
		for _, child := range v {
			convoAIStrictSchema(child)
		}
	case []any:
		for _, child := range v {
			convoAIStrictSchema(child)
		}
	}
}
