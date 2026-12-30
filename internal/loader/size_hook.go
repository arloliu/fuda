package loader

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/arloliu/fuda/internal/bytesize"
	"gopkg.in/yaml.v3"
)

var sizePattern = regexp.MustCompile(`^([\d.]+)([a-zA-Z]+)$`)

// preprocessSizeNodesForType walks a YAML node tree and converts size string values
// to integer values (bytes), but only for numeric target fields.
// Examples: "1KiB" → "1024", "1GB" → "1000000000"
//
// This avoids coercing values for string fields while still supporting size strings
// for numeric fields in structs.
//
// Values for durationType keep their text, because it would read the converted size as nanoseconds.
// An alias shares its node with the anchor, so it still gets the size if the anchor is a numeric field.
func preprocessSizeNodesForType(node *yaml.Node, targetType, durationType reflect.Type) {
	if node == nil {
		return
	}
	if targetType != nil && targetType.Kind() == reflect.Pointer {
		targetType = targetType.Elem()
	}

	switch node.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		for _, child := range node.Content {
			preprocessSizeNodesForType(child, targetType, durationType)
		}
	case yaml.MappingNode:
		switch {
		case targetType != nil && targetType.Kind() == reflect.Struct:
			fieldMap := sizeFieldTypeMap(targetType, durationType)
			for i := 0; i < len(node.Content); i += 2 {
				keyNode := node.Content[i]
				valNode := node.Content[i+1]
				if keyNode.Kind != yaml.ScalarNode {
					continue
				}
				fieldType, ok := fieldMap[keyNode.Value]
				if !ok {
					continue
				}
				preprocessSizeNodesForType(valNode, fieldType, durationType)
			}
		case targetType != nil && targetType.Kind() == reflect.Map:
			valType := targetType.Elem()
			if pointsTo(valType, durationType) {
				return
			}
			for i := 0; i < len(node.Content); i += 2 {
				preprocessSizeNodesForType(node.Content[i+1], valType, durationType)
			}
		default:
			// Unknown target type; avoid coercion
		}
	case yaml.ScalarNode:
		// Only process string nodes that look like size strings and map to numeric types
		if node.Tag == "!!str" && isNumericType(targetType) {
			convertSizeNode(node)
		}
	case yaml.AliasNode:
		// Aliases are resolved by yaml.Decode, no preprocessing needed
	}
}

func convertSizeNode(node *yaml.Node) {
	if matches := sizePattern.FindStringSubmatch(node.Value); len(matches) == 3 {
		numStr := matches[1]
		unitStr := matches[2]

		if val, ok := bytesize.ParseToBigInt(numStr, unitStr); ok {
			// Update node to be an integer
			node.Tag = "!!int"
			node.Value = val.String()
		}
	}
}

// sizeFieldTypeMap is yamlFieldTypeMap without the keys that decode into a durationType field.
// Only the YAML key counts: a JSON name of the duration field can be the YAML key of another field.
func sizeFieldTypeMap(t, durationType reflect.Type) map[string]reflect.Type {
	result := yamlFieldTypeMap(t)
	for i := range t.NumField() {
		field := t.Field(i)
		if field.IsExported() && pointsTo(field.Type, durationType) {
			name, _ := yamlFieldKey(field)
			delete(result, name)
		}
	}

	return result
}

// pointsTo reports whether t is want, or a pointer to it at any depth.
func pointsTo(t, want reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	return t == want
}

func isNumericType(t reflect.Type) bool {
	if t == nil {
		return false
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	//nolint:exhaustive // Only numeric kinds should return true.
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	default:
		return false
	}
}

func yamlFieldTypeMap(t reflect.Type) map[string]reflect.Type {
	result := make(map[string]reflect.Type)
	for i := range t.NumField() {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		addTag := func(tagKey string) {
			tag := field.Tag.Get(tagKey)
			name := strings.Split(tag, ",")[0]
			if name == "-" {
				return
			}
			if name == "" {
				name = field.Name
			}
			result[name] = field.Type
		}

		addTag("yaml")
		addTag("json")
	}

	return result
}
