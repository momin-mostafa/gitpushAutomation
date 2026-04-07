package ui

import (
	"fmt"
	"os/exec"
)

type Model struct {
	counter int
}

func NewModel() Model {
	return Model{
		counter: 0,
	}
}

func (m Model) checkGitRepo() bool {

	gitFileName := ".git\n"

	out, err := exec.Command("git", "rev-parse", "--git-dir").Output()

	if err != nil {
		fmt.Println("Error:", err)
		return false
	}

	fmt.Println("Output : ", out)

	return string(out) == gitFileName
}

func (m Model) decrement() Model {
	m.counter--
	return m
}
