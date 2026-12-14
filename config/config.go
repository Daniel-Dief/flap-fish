package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Settings concentra todos os parâmetros ajustáveis da partida.
type Settings struct {
	ScreenW           int
	ScreenH           int
	GForce            int32
	MaxFallSpeed      int64
	MaxJumpForce      int64
	PipeWidth         float32
	PipeSpeed         int64
	PipeSpaceSize     int32
	PipeSpawnDistance int
	MaxPipeAmount     int
	MutationRate      float64
	PopulationSize    int
}

// Load lê o arquivo .env e permite que variáveis de ambiente sobrescrevam os valores.
func Load(path string) (Settings, error) {
	fileValues, err := readDotEnv(path)
	if err != nil {
		return Settings{}, err
	}

	get := func(key string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}
		return fileValues[key]
	}

	var (
		s        Settings
		problems []string
	)

	setInt := func(key string, dst *int) {
		value, err := strconv.Atoi(strings.TrimSpace(get(key)))
		if err != nil {
			problems = append(problems, key)
			return
		}
		*dst = value
	}
	setInt32 := func(key string, dst *int32) {
		value, err := strconv.ParseInt(strings.TrimSpace(get(key)), 10, 32)
		if err != nil {
			problems = append(problems, key)
			return
		}
		*dst = int32(value)
	}
	setInt64 := func(key string, dst *int64) {
		value, err := strconv.ParseInt(strings.TrimSpace(get(key)), 10, 64)
		if err != nil {
			problems = append(problems, key)
			return
		}
		*dst = value
	}
	setFloat32 := func(key string, dst *float32) {
		value, err := strconv.ParseFloat(strings.TrimSpace(get(key)), 32)
		if err != nil {
			problems = append(problems, key)
			return
		}
		*dst = float32(value)
	}
	setFloat64 := func(key string, dst *float64) {
		value, err := strconv.ParseFloat(strings.TrimSpace(get(key)), 64)
		if err != nil {
			problems = append(problems, key)
			return
		}
		*dst = value
	}

	setInt("SCREEN_WIDTH", &s.ScreenW)
	setInt("SCREEN_HEIGHT", &s.ScreenH)
	setInt32("GRAVITY_FORCE", &s.GForce)
	setInt64("MAX_FALL_SPEED", &s.MaxFallSpeed)
	setInt64("MAX_JUMP_FORCE", &s.MaxJumpForce)
	setFloat32("PIPE_WIDTH", &s.PipeWidth)
	setInt64("PIPE_SPEED", &s.PipeSpeed)
	setInt32("PIPE_SPACE_SIZE", &s.PipeSpaceSize)
	setInt("PIPE_SPAWN_DISTANCE", &s.PipeSpawnDistance)
	setInt("MAX_PIPE_AMOUNT", &s.MaxPipeAmount)
	setFloat64("MUTATION_RATE", &s.MutationRate)
	setInt("POPULATION_SIZE", &s.PopulationSize)

	if len(problems) > 0 {
		return Settings{}, fmt.Errorf("configurações inválidas ou ausentes: %s", strings.Join(problems, ", "))
	}

	return s, nil
}

func readDotEnv(path string) (map[string]string, error) {
	values := make(map[string]string)

	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return values, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir %s: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ler %s: %w", path, err)
	}

	return values, nil
}
