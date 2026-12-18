package config

import (
	"errors"
	"fmt"
	"strings"

	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

func SplitSourceName(name string) (source, toolName string) {
	parts := strings.SplitN(name, "/", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "", name
}

func (c *Config) GetValidToolNames() []string {
	var toolNames []string
	for sourceName, source := range c.MetadataSources {
		for _, tool := range source.Content.Tools {
			toolNames = append(toolNames, tool.Name, fmt.Sprintf("%s/%s", sourceName, tool.Name))
		}
	}
	return toolNames
}

func (c *Config) GetAllTools() (tools []*tool.Tool) {
	for _, source := range c.MetadataSources {
		logging.Debugf("Processing source: %+v", source)
		for _, tool := range source.Content.Tools {
			tools = append(tools, &tool)
		}
	}
	return tools
}

func (c *Config) GetToolByName(name string) (*tool.Tool, error) {
	sourceName, toolName := SplitSourceName(name)

	if len(sourceName) > 0 {
		source, ok := c.MetadataSources[sourceName]
		if !ok {
			return nil, fmt.Errorf("metadata source not found: %s", sourceName)
		}

		tool, err := source.Content.GetByName(toolName)
		if err == nil {
			return tool, nil
		}

		return nil, fmt.Errorf("tool not found in metadata source: %s", name)
	}

	var results []*tool.Tool
	for _, source := range c.MetadataSources {
		tool, err := source.Content.GetByName(name)
		if err == nil {
			results = append(results, tool)
		}
	}
	if len(results) == 0 {
		return nil, errors.New("tool not found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("multiple tools found with the same name: %+v", results)
	}

	return results[0], nil
}

func (c *Config) GetToolsByTags(tagNames []string) (*tool.Tools, error) {
	var toolList tool.Tools
	for _, source := range c.MetadataSources {
		for _, tool := range source.Content.Tools {
			for _, tag := range tagNames {
				if tool.HasTag(tag) {
					toolList.Tools = append(toolList.Tools, tool)
				}
			}
		}
	}

	return &toolList, nil
}

func (c *Config) ResolveDependencies(plannedTools *tool.Tools, tool *tool.Tool) error {
	sourceName := tool.Source
	source, ok := c.MetadataSources[sourceName]
	if !ok {
		return fmt.Errorf("metadata source not found: %s", sourceName)
	}

	//

	return nil
}
