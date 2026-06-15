package main

import (
	"context"
	"fmt"
	"os"

	"storyc/core/stages/stage1"
	"storyc/core/stages/stage2"
	"storyc/core/stages/stage3"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	switch os.Args[1] {
	case "stage1":
		runStage1(os.Args[2:])
	case "stage2":
		runStage2(os.Args[2:])
	case "stage3":
		runStage3()
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("usage: storyc stage1 <source...> | stage2 <主线目标> | stage3")
}

func runStage1(sources []string) {
	if len(sources) == 0 {
		fmt.Println("usage: storyc stage1 <source...>")
		os.Exit(1)
	}
	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	result, err := stage1.Run(context.Background(), stage1.Request{
		WorkDir: workDir,
		Sources: sources,
		Agent:   stage1.NewLocalAgent(),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.MaterialPackPath)
}

func runStage2(args []string) {
	if len(args) == 0 {
		fmt.Println("usage: storyc stage2 <主线目标>")
		os.Exit(1)
	}
	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	result, err := stage2.Run(context.Background(), stage2.Request{
		WorkDir: workDir,
		Goal:    args[0],
		Agent:   stage2.NewLocalAgent(),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.MainlineBlueprintPath)
}

func runStage3() {
	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	result, err := stage3.Run(context.Background(), stage3.Request{
		WorkDir: workDir,
		Agent:   stage3.NewLocalAgent(),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.EventDraftsPath)
}
