package main

import (
	"os"
	"strconv"
	"strings"
)

func loadConfig() {
	fileEnv := parseDotEnv(".env")

	get := func(key string) string {
		if v, ok := os.LookupEnv(key); ok {
			return v
		}
		return fileEnv[key]
	}

	applyFloat(get("PIPE_SPAWN_RATE"), &pipeSpawnRate)
	applyFloat(get("MUTATION_RATE"), &mutationRate)
	applyInt(get("SCREEN_WIDTH"), &screenW)
	applyInt(get("SCREEN_HEIGHT"), &screenH)
	applyInt(get("GRAVITY_FORCE"), &gForce)
	applyInt(get("MAX_FALL_SPEED"), &maxFallSpeed)
	applyInt(get("MAX_JUMP_FORCE"), &maxJumpForce)
	applyInt(get("MAX_JUMP_FORCE"), &maxJumpForce)
	applyInt(get("MAX_JUMP_FORCE"), &maxJumpForce)
	applyInt(get("PIPE_SPACE_SIZE"), &pipeSpaceSize)
	applyInt(get("PIPE_SPEED"), &pipeSpeed)

}

func parseDotEnv(path string) map[string]string {
	values := make(map[string]string)

	data, err := os.ReadFile(path)
	if err != nil {
		return values
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		values[key] = value
	}

	return values
}

func applyFloat(value string, target *float64) {
	v, err := strconv.ParseFloat(value, 64)
	if err == nil {
		*target = v
	}
}

func applyInt(value string, target *int) {
	v, err := strconv.ParseInt(value, 0, 0)
	if err == nil {
		*target = int(v)
	}
}
