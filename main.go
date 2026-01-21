package main

import (
	"github.com/pankajgarkoti/binaural-cli/cmd"
	_ "github.com/pankajgarkoti/binaural-cli/internal/presets" // Register presets
)

func main() {
	cmd.Execute()
}
