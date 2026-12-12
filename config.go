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

	applyFloat64(get("MUTATION_RATE"), &mutationRate)
	applyFloat32(get("PIPE_WIDTH"), &pipeWidth)
	applyInt64(get("MAX_FALL_SPEED"), &maxFallSpeed)
	applyInt64(get("MAX_JUMP_FORCE"), &maxJumpForce)
	applyInt64(get("MAX_JUMP_FORCE"), &maxJumpForce)
	applyInt64(get("MAX_JUMP_FORCE"), &maxJumpForce)
	applyInt64(get("PIPE_SPEED"), &pipeSpeed)
	applyInt32(get("PIPE_SPACE_SIZE"), &pipeSpaceSize)
	applyInt32(get("GRAVITY_FORCE"), &gForce)
	applyInt(get("SCREEN_WIDTH"), &screenW)
	applyInt(get("SCREEN_HEIGHT"), &screenH)
	applyInt(get("POPULATION_SIZE"), &populationSize)
	applyInt(get("PIPE_SPAWN_DISTANCE"), &pipeSpawnDistance)
	applyInt(get("MAX_PIPE_AMOUNT"), &maxPipeAmount)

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

func applyFloat64(value string, target *float64) {
	v, err := strconv.ParseFloat(value, 64)
	if err == nil {
		*target = v
	}
}

func applyFloat32(value string, target *float32) {
	v, err := strconv.ParseFloat(value, 32)
	if err == nil {
		*target = float32(v)
	}
}

func applyInt64(value string, target *int64) {
	v, err := strconv.ParseInt(value, 0, 64)
	if err == nil {
		*target = int64(v)
	}
}

func applyInt32(value string, target *int32) {
	v, err := strconv.ParseInt(value, 0, 32)
	if err == nil {
		*target = int32(v)
	}
}

func applyInt(value string, target *int) {
	v, err := strconv.ParseInt(value, 0, 0)
	if err == nil {
		*target = int(v)
	}
}
