// Package controler provides a way to start and stop the pipeline.
package controler

// Start initializes the pipeline and returns any error encountered.
func Start() error {
	return startPipeline()
}

// Stop stops the pipeline.
func Stop() {
	stopPipeline()
	closeStageChannels()
}
