package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/fatih/color"
)

type Config struct {
	WorkTime    int
	RelaxTime   int
	Cycles      int
	MusicDir    string
	CurrentSong string
	RepeatMode  bool
}

var config Config
var musicProcess *exec.Cmd

func main() {
	clearScreen()
	printAsciiArt("assets/ascii_art/welcome.txt")

	// Инициализация конфигурации
	initConfig()

	// Обработка Ctrl+C
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-signalChan
		cleanup()
		os.Exit(0)
	}()

	// Запуск Pomodoro
	startPomodoro()
}

func initConfig() {
	reader := bufio.NewReader(os.Stdin)

	color.Cyan("=== Pomodoro Anime Tracker Configuration ===")

	// Ввод времени работы
	fmt.Print("Work duration (minutes, default 25): ")
	workInput, _ := reader.ReadString('\n')
	workInput = strings.TrimSpace(workInput)
	if workInput == "" {
		config.WorkTime = 25
	} else {
		config.WorkTime, _ = strconv.Atoi(workInput)
	}

	// Ввод времени отдыха
	fmt.Print("Relax duration (minutes, default 5): ")
	relaxInput, _ := reader.ReadString('\n')
	relaxInput = strings.TrimSpace(relaxInput)
	if relaxInput == "" {
		config.RelaxTime = 5
	} else {
		config.RelaxTime, _ = strconv.Atoi(relaxInput)
	}

	// Ввод количества циклов
	fmt.Print("Number of cycles (default 4): ")
	cyclesInput, _ := reader.ReadString('\n')
	cyclesInput = strings.TrimSpace(cyclesInput)
	if cyclesInput == "" {
		config.Cycles = 4
	} else {
		config.Cycles, _ = strconv.Atoi(cyclesInput)
	}

	// Выбор директории с музыкой
	fmt.Print("Music directory (default ./assets/music): ")
	musicInput, _ := reader.ReadString('\n')
	config.MusicDir = strings.TrimSpace(musicInput)
	if config.MusicDir == "" {
		config.MusicDir = "./assets/music"
	}

	// Проверка существования директории
	if _, err := os.Stat(config.MusicDir); os.IsNotExist(err) {
		color.Yellow("Directory doesn't exist. Creating...")
		os.MkdirAll(config.MusicDir, 0755)
	}

	config.RepeatMode = false
}

func startPomodoro() {
	clearScreen()

	// Горутина для обработки команд
	go handleCommands()

	for cycle := 1; cycle <= config.Cycles; cycle++ {
		color.Green("\n=== Cycle %d/%d ===", cycle, config.Cycles)

		// Рабочий интервал
		printAsciiArt("assets/ascii_art/work.txt")
		color.Red("WORK TIME: %d minutes", config.WorkTime)
		playRandomMusic()
		countdown(config.WorkTime*60, "work")
		stopMusic()

		if cycle == config.Cycles {
			break
		}

		// Перерыв
		printAsciiArt("assets/ascii_art/rest.txt")
		color.Green("BREAK TIME: %d minutes", config.RelaxTime)
		playRandomMusic()
		countdown(config.RelaxTime*60, "break")
		stopMusic()
	}

	// Завершение
	printAsciiArt("assets/ascii_art/complete.txt")
	color.Magenta("Pomodoro session complete! Great job!")
}

func countdown(seconds int, mode string) {
	for i := seconds; i > 0; i-- {
		clearLine()
		minutes := i / 60
		secs := i % 60

		var timerColor *color.Color
		if mode == "work" {
			timerColor = color.New(color.FgRed, color.Bold)
		} else {
			timerColor = color.New(color.FgGreen, color.Bold)
		}

		timerColor.Printf("Time remaining: %02d:%02d", minutes, secs)

		// Прогресс-бар
		total := seconds
		progress := 50 * (total - i) / total
		fmt.Print(" [")
		for j := 0; j < 50; j++ {
			if j < progress {
				fmt.Print("█")
			} else {
				fmt.Print("░")
			}
		}
		fmt.Print("]")

		time.Sleep(1 * time.Second)
	}
	fmt.Println()
}

func playRandomMusic() {
	// Поиск файлов в директории
	files, err := os.ReadDir(config.MusicDir)
	if err != nil || len(files) == 0 {
		color.Yellow("No music files found in %s", config.MusicDir)
		return
	}

	// Выбор случайного файла (упрощённая версия)
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".mp3") ||
			strings.HasSuffix(file.Name(), ".wav") ||
			strings.HasSuffix(file.Name(), ".flac") {
			config.CurrentSong = file.Name()
			break
		}
	}

	if config.CurrentSong == "" {
		return
	}

	songPath := fmt.Sprintf("%s/%s", config.MusicDir, config.CurrentSong)

	// Воспроизведение через mpv (установите: sudo pacman -S mpv)
	args := []string{songPath, "--no-terminal", "--no-video"}
	if config.RepeatMode {
		args = append(args, "--loop")
	}

	musicProcess = exec.Command("mpv", args...)

	// Запуск в фоне
	err = musicProcess.Start()
	if err != nil {
		color.Yellow("Could not play music: %v", err)
		color.Yellow("Install mpv: sudo pacman -S mpv")
	}
}

func stopMusic() {
	if musicProcess != nil && musicProcess.Process != nil {
		musicProcess.Process.Signal(os.Interrupt)
	}
}

func handleCommands() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\nCommand (repeat/pause/skip/quit): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "repeat", "r":
			config.RepeatMode = !config.RepeatMode
			if config.RepeatMode {
				color.Cyan("Repeat mode: ON")
			} else {
				color.Cyan("Repeat mode: OFF")
			}

		case "pause", "p":
			// Пауза музыки через mpv (требует IPC)
			color.Yellow("Pause feature requires mpv IPC setup")

		case "skip", "s":
			stopMusic()
			playRandomMusic()
			color.Cyan("Skipped to next track")

		case "quit", "q":
			cleanup()
			os.Exit(0)

		case "":
			// Просто продолжаем
		}
	}
}

func printAsciiArt(filename string) {
	if _, err := os.Stat(filename); err == nil {
		content, _ := os.ReadFile(filename)
		color.Cyan(string(content))
	}
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func clearLine() {
	fmt.Print("\r\033[K")
}

func cleanup() {
	stopMusic()
	color.Yellow("\nCleaning up... Goodbye!")
}
