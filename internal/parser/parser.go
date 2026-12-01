package parser

import (
	"fmt"
	"os"
	"strings"
	"raku/internal/util"
)

var Modules = make(map[string]string)

func Parser(path string) {

	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)

		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
			value = strings.TrimPrefix(value, "[")
			value = strings.TrimSuffix(value, "]")
			items := strings.Split(value, ",")

			fmt.Println("key = ", key)

			for _, item := range items {
				item = strings.TrimSpace(item)
				item = strings.Trim(item, `"`)

				parts := strings.SplitN(item, ":", 2)

				if len(parts) != 2 {
					continue
				}

				moduleName := parts[0]
				moduleVersion := parts[1]

				Modules[moduleName] = moduleVersion
			}

			fmt.Println(Modules)
		}
		value = strings.Trim(value, `"`)
	}
}

func ReturnVersion(path string, module string) {
	Parser(path)
	println(Modules[module])
}

func ReturnModules() map[string]string {
	Parser(util.FindInitDir())
	return Modules
}