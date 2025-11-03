package main

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
)

func walkYaml(data []byte) (*yaml.Node, error) {
	root := &yaml.Node{}
	if err := yaml.Unmarshal(data, root); err != nil {
		return nil, fmt.Errorf("failed to unmarshal yaml data due to %w", err)
	}
	return root, nil
}

func walkNodes(prefix string, node *yaml.Node, scan func(key string, value string)) {
	//if prefix != "" {
	//	prefix = prefix + "."
	//}
	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			walkNodes(prefix, child, scan)
		}
	case yaml.MappingNode:
		for i := 0; i < len(node.Content); i += 2 {
			keyNode := node.Content[i]
			valueNode := node.Content[i+1]

			//fullKey := prefix + keyNode.Value
			var fullKey string
			if prefix != "" {
				fullKey = fmt.Sprintf("%s.%s", prefix, keyNode.Value)
			} else {
				fullKey = keyNode.Value
			}
			if valueNode.Kind == yaml.ScalarNode {
				scan(fullKey, valueNode.Value)
			} else {
				walkNodes(fullKey, valueNode, scan)
			}
		}
	case yaml.SequenceNode:
		for idx, child := range node.Content {
			itemKey := fmt.Sprintf("%s[%d]", prefix, idx)
			if child.Kind == yaml.ScalarNode {
				scan(itemKey, child.Value)
			} else {
				walkNodes(itemKey, child, scan)
			}
		}
	case yaml.ScalarNode:
		scan(prefix, node.Value)
	default:
	}
}

func ParseYaml(fileName string) (map[string]string, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("Failed to read %s file due to: %w", fileName, err)
	}
	root, err := walkYaml(data)
	if err != nil {
		return nil, err
	}
	result := make(map[string]string)
	walkNodes("", root, func(key string, value string) {
		result[key] = value
	})
	return result, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: yaml2json <yaml file>")
		os.Exit(1)
	}

	values, err := ParseYaml(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for key, value := range values {
		fmt.Printf("%s=%s\n", key, value)
	}
}
