package audio

import "sync/atomic"

// OutputProcessor receives stereo float PCM at 48 kHz on the output thread.
// The samples may be rewritten for local playback after sending the original
// mix to other devices. queuedFrames is the local queue ahead of this block.
type OutputProcessor interface {
	Process(samples []float32, queuedFrames int)
}
type processorSlot struct{ output OutputProcessor }

var processor atomic.Pointer[processorSlot]

func SetOutputProcessor(output OutputProcessor) {
	if output == nil {
		processor.Store(nil)
		return
	}
	processor.Store(&processorSlot{output})
}
