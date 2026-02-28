package utils

import (
	"context"
	"runtime"
	"sync"
)

type ProcessorFunc[InputType any, OutputType any] func(ctx context.Context, index int, input InputType) (OutputType, error)

type result[OutputType any] struct {
	Index int
	Value OutputType
	Error error
}

type ProcessorManager[InputType any, OutputType any] struct {
	inputs     []InputType
	processor  ProcessorFunc[InputType, OutputType]
	maxWorkers int
}

func NewParallelManager[InputType any, OutputType any]() *ProcessorManager[InputType, OutputType] {
	return &ProcessorManager[InputType, OutputType]{
		maxWorkers: runtime.NumCPU(),
	}
}

func (b *ProcessorManager[InputType, OutputType]) WithInputs(inputs []InputType) *ProcessorManager[InputType, OutputType] {
	b.inputs = inputs
	return b
}

func (b *ProcessorManager[InputType, OutputType]) WithProcessor(processor ProcessorFunc[InputType, OutputType]) *ProcessorManager[InputType, OutputType] {
	b.processor = processor
	return b
}

func (b *ProcessorManager[InputType, OutputType]) WithMaxWorkers(n int) *ProcessorManager[InputType, OutputType] {
	if n > 0 {
		b.maxWorkers = n
	}
	return b
}

func (b *ProcessorManager[InputType, OutputType]) Execute(ctx context.Context) ([]OutputType, []error) {
	numInputs := len(b.inputs)
	results := make([]OutputType, numInputs)
	errorsSlice := make([]error, numInputs)

	if numInputs == 0 {
		return results, errorsSlice
	}

	type job struct {
		Index int
		Input InputType
	}

	jobsChan := make(chan job, numInputs)
	resultsChan := make(chan result[OutputType], numInputs)
	var wg sync.WaitGroup

	for i := 0; i < b.maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobsChan {
				output, err := b.processor(ctx, job.Index, job.Input)
				resultsChan <- result[OutputType]{
					Index: job.Index,
					Value: output,
					Error: err,
				}
			}
		}()
	}

	for i, input := range b.inputs {
		jobsChan <- job{Index: i, Input: input}
	}
	close(jobsChan)

	wg.Wait()
	close(resultsChan)

	for res := range resultsChan {
		results[res.Index] = res.Value
		errorsSlice[res.Index] = res.Error
	}

	return results, errorsSlice
}
