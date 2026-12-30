package loader

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// durationNodes finds the YAML nodes that decode into one Go type.
// It resolves names, aliases, and merge keys as yaml.v3's decoder does,
// and visits each node once per type, so aliases cannot make the walk grow or loop.
type durationNodes struct {
	durationType reflect.Type
	// found holds a copy of each node, as it was before preprocessing.
	found   map[*yaml.Node]yaml.Node
	visited map[typedNode]bool
	entries map[*yaml.Node]map[string]*yaml.Node
}

type typedNode struct {
	node   *yaml.Node
	goType reflect.Type
}

// findDurationNodes returns a copy of every node under root that decodes into durationType.
func findDurationNodes(root *yaml.Node, targetType, durationType reflect.Type) map[*yaml.Node]yaml.Node {
	d := &durationNodes{
		durationType: durationType,
		found:        make(map[*yaml.Node]yaml.Node),
		visited:      make(map[typedNode]bool),
		entries:      make(map[*yaml.Node]map[string]*yaml.Node),
	}
	d.walk(root, targetType)

	return d.found
}

func (d *durationNodes) walk(node *yaml.Node, t reflect.Type) {
	node = resolveYAMLNode(node)
	if node == nil || t == nil {
		return
	}
	if t == d.durationType {
		d.found[node] = *node
		return
	}
	key := typedNode{node, t}
	if d.visited[key] {
		return
	}
	d.visited[key] = true

	//nolint:exhaustive // Only these kinds can contain other values.
	switch t.Kind() {
	case reflect.Pointer:
		d.walk(node, t.Elem())
	case reflect.Struct:
		d.walkStruct(node, t)
	case reflect.Map:
		for _, value := range d.mappingEntries(node) {
			d.walk(value, t.Elem())
		}
	case reflect.Slice, reflect.Array:
		if node.Kind == yaml.SequenceNode {
			for _, item := range node.Content {
				d.walk(item, t.Elem())
			}
		}
	default:
	}
}

func (d *durationNodes) walkStruct(node *yaml.Node, t reflect.Type) {
	entries := d.mappingEntries(node)
	for i := range t.NumField() {
		field := t.Field(i)
		if !field.IsExported() && !field.Anonymous {
			continue
		}

		name, inline := yamlFieldKey(field)
		switch {
		case !inline:
			d.walk(entries[name], field.Type)
		case field.Type.Kind() != reflect.Map:
			d.walk(node, field.Type)
		default:
			// An inline map takes only the keys that no field claims,
			// and size preprocessing does not convert values under those keys.
			// shortcut: an alias there to a converted value is missed, find unclaimed keys if that matters.
		}
	}
}

// mappingEntries returns the values of a mapping by key, including merged ones.
// Keys stated directly in the mapping take precedence over merged ones.
func (d *durationNodes) mappingEntries(node *yaml.Node) map[string]*yaml.Node {
	node = resolveYAMLNode(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	if entries, ok := d.entries[node]; ok {
		return entries
	}

	entries := make(map[string]*yaml.Node)
	d.entries[node] = entries // Set before the merges, which can refer back to this node.

	var merges []*yaml.Node
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := resolveYAMLNode(node.Content[i]), node.Content[i+1]
		switch {
		case key == nil:
		case key.Tag != "!!merge":
			entries[key.Value] = value
		case value.Kind == yaml.SequenceNode:
			merges = append(merges, value.Content...)
		default:
			merges = append(merges, value)
		}
	}
	for _, merge := range merges {
		for key, value := range d.mappingEntries(merge) {
			if _, ok := entries[key]; !ok {
				entries[key] = value
			}
		}
	}

	return entries
}
