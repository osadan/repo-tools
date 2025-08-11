package videochunks

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// split-video.go: Video chunking logic implementation

// SplitVideo splits a video file into chunks by duration or size using FFmpeg.
// Only one of duration or size should be specified.
func SplitVideo(input, output, duration, size string) error {
    // Argument validation
    if input == "" {
        return errors.New("input file is required")
    }
    if output == "" {
        return errors.New("output directory is required")
    }
    if (duration == "" && size == "") || (duration != "" && size != "") {
        return errors.New("specify either duration or size, but not both")
    }

    // Derive output file pattern from input file name
    base := filepath.Base(input)
    ext := filepath.Ext(base)
    name := strings.TrimSuffix(base, ext)
    outputPattern := filepath.Join(output, fmt.Sprintf("%s_%%03d%s", name, ext))


    // "-c:v", "libx264",   "-g" "25",  "-b:a", "128k",     
    // "-preset", "medium", "-crf", "23",   "-b:a", "128k",      
    //  "-preset", "slower", "-crf", "18",   "-b:a", "192k",      
    // Build FFmpeg command
    var cmd *exec.Cmd
    var bitrate string = "192k"
    var crf string = "18"
    var preset string = "slower"

    if duration != "" {
        cmd = exec.Command(
            "ffmpeg", "-i", input, "-map", "0:0","-map","0:1",
            "-c:v", "libx264", "-preset", preset, "-crf", crf, "-g", "25", 
            "-c:a", "aac", "-b:a", bitrate,  "-reset_timestamps", "1",
            "-segment_time", duration, "-f", "segment", outputPattern,
        )
    } else if size != "" {
        cmd = exec.Command(
            "ffmpeg", "-i", input,  "-map", "0:0","-map","0:1",
            "-c:v", "libx264", "-preset", "medium", "-crf", "23", "-g", "25", 
            "-c:a", "aac", "-b:a", "128k",  "-reset_timestamps", "1",
            "-f", "segment", "-hls_segment_size", "100000", outputPattern,
        )
    }

    // Log the command before execution
    fmt.Printf("Executing command: %s\n", strings.Join(cmd.Args, " "))

    // Run FFmpeg command
    outputBytes, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("ffmpeg error: %v\nOutput: %s", err, string(outputBytes))
    }
    return nil
} 