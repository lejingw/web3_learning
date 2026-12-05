package main

import (
	"fmt"
	"sync"
	"time"
)

// Task 表示一个可以被调度的任务：名字 + 具体执行函数
type Task struct {
	Name string
	Fn   func()
}

// TaskResult 记录一个任务的执行结果
type TaskResult struct {
	Name     string
	Duration time.Duration
}

// RunTasks 并发执行所有任务，返回每个任务的耗时统计
// 内部用 goroutine 并发跑，WaitGroup 等全部完成
func RunTasks(tasks []Task) []TaskResult {
	results := make([]TaskResult, len(tasks))
	var wg sync.WaitGroup

	for i, task := range tasks {
		wg.Add(1)
		go func(i int, task Task) {
			defer wg.Done()
			start := time.Now()
			task.Fn()
			results[i] = TaskResult{Name: task.Name, Duration: time.Since(start)}
		}(i, task)
	}

	wg.Wait()
	return results
}

func main() {
	tasks := []Task{
		{Name: "下载文件", Fn: func() { time.Sleep(200 * time.Millisecond) }},
		{Name: "处理数据", Fn: func() { time.Sleep(100 * time.Millisecond) }},
		{Name: "调用接口", Fn: func() { time.Sleep(300 * time.Millisecond) }},
		{Name: "写数据库", Fn: func() { time.Sleep(50 * time.Millisecond) }},
	}

	start := time.Now()
	results := RunTasks(tasks)
	total := time.Since(start)

	fmt.Println("---------- 任务执行报告 ----------")
	for _, r := range results {
		fmt.Printf("任务 [%s] 耗时: %v\n", r.Name, r.Duration)
	}
	fmt.Printf("所有任务总耗时: %v（串行执行需要约 %v）\n", total, 650*time.Millisecond)
}
