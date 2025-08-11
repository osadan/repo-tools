# Plan for Splitting Video into Chunks Using FFmpeg and Go

## Objective
Create a command-line interface (CLI) tool using Go and FFmpeg to efficiently split a video file into smaller chunks of specified duration or size.

---

## 1. Setup Environment
- **Go Installation:** Ensure Go is installed (https://golang.org/dl/).
- **FFmpeg Installation:** Install FFmpeg (https://ffmpeg.org/download.html).
- **PATH:** Ensure FFmpeg is in your system PATH for CLI access.

---

## 2. Project Structure and Initialization
- Use the existing project structure:
  - Place the CLI command implementation in the `cmd/` directory (e.g., `cmd/video_split.go`).
  - Implement the video chunking logic in a new directory: `lib/videochunks/` (e.g., `lib/videochunks/splitter.go`).
  - Export reusable logic from `lib/videochunks/` for use by the CLI.

---

## 3. Install Necessary Packages
- Use Go standard library for file operations and command execution (`os`, `os/exec`, `flag`, `fmt`, `errors`).
- Consider third-party packages for enhanced CLI parsing if needed (e.g., `spf13/cobra`).

---

## 4. Test-Driven Development: Write Unit Tests First
- Before implementing the video chunking logic, write unit tests in `lib/videochunks/splitter_test.go`.
- Cover the following scenarios:
  - Building the correct FFmpeg command for duration-based chunking.
  - Building the correct FFmpeg command for size-based chunking.
  - Handling invalid or missing arguments.
  - Simulating FFmpeg execution and error handling (using mocks or stubs).
- Ensure tests are clear, isolated, and do not require actual video files or FFmpeg execution for logic validation.

---

## 5. Coding the CLI (in `cmd/`)
- Add a new command file, e.g., `video_split.go`:
  - Parse command-line arguments:
    - `--input` (string): Path to input video file (required)
    - `--output` (string): Output directory for chunks (required)
    - `--duration` (string): Chunk duration (e.g., 5m, 10m)
    - `--size` (string): Chunk size (e.g., 100M)
    - `--preset` (string): Encoding preset (Web, Broadcast, Cinema)
    - Only one of `--duration` or `--size` should be specified at a time.
  - Validate arguments and check file/directory existence.
  - Call the video chunking logic from `lib/videochunks/`.
  - Provide clear user feedback and error messages.

## 6. Video Encoding Presets
- Implement three encoding presets with different quality/compression settings:
  - **Web Preset**: Optimized for web streaming and smaller file sizes
    - CRF: 23
    - Preset: medium
    - Audio bitrate: 128k
  - **Broadcast Preset**: Balanced quality for broadcast applications
    - CRF: 20
    - Preset: slow
    - Audio bitrate: 192k
  - **Cinema Preset**: High quality for cinematic applications
    - CRF: 18
    - Preset: slower
    - Audio bitrate: 256k
- Add consistent FFmpeg parameters across all presets:
  - Video codec: libx264
  - Audio codec: aac
  - Reset timestamps: enabled
- If no preset is specified, use copy mode (existing behavior)

---

## 6. Implement Video Chunking Logic (in `lib/videochunks/`)
- Create a package in `lib/videochunks/` (e.g., `splitter.go`):
  - Build the appropriate FFmpeg command based on user input:
    - **By duration:**
      ```sh
      ffmpeg -i input.mp4 -c copy -map 0 -segment_time 600 -f segment output%03d.mp4
      ```
    - **By size:** (use FFmpeg's `-fs` or segment muxer with size limit)
  - Use `os/exec` to run FFmpeg and capture output/errors.
  - Customize output file naming (e.g., `output001.mp4`).
  - Export functions for use by the CLI.

---

## 7. Implement Video Chunking Logic (in `lib/videochunks/`)
- Create a package in `lib/videochunks/` (e.g., `splitter.go`):
  - Build the appropriate FFmpeg command based on user input and preset:
    - **By duration with preset:**
      ```sh
      ffmpeg -i input.mp4 -c:v libx264 -c:a aac -reset_timestamps 1 -crf 23 -preset medium -b:a 128k -segment_time 600 -f segment output%03d.mp4
      ```
    - **By duration without preset (copy mode):**
      ```sh
      ffmpeg -i input.mp4 -c copy -map 0:0 -map 0:1 -segment_time 600 -f segment output%03d.mp4
      ```
    - **By size with preset:** (use FFmpeg's `-fs` or segment muxer with size limit)
  - Implement preset parameter mapping and validation.
  - Use `os/exec` to run FFmpeg and capture output/errors.
  - Customize output file naming (e.g., `output001.mp4`).
  - Export functions for use by the CLI.

## 8. Preset Configuration System
- Create preset configuration structures:
  - Define VideoPreset struct with CRF, Preset, and AudioBitrate fields.
  - Implement preset validation and parameter application.
  - Map preset names (Web, Broadcast, Cinema) to their respective configurations.
  - Ensure backward compatibility with existing copy mode behavior.
  - Add preset documentation and usage examples.

## 9. Implement Error Handling
- Handle missing/invalid input file.
- Handle invalid duration/size values.
- Handle invalid preset values.
- Handle FFmpeg execution errors (non-zero exit codes, missing binary).
- Provide clear error messages to the user.

---

## 10. Testing
- Test with various video formats (mp4, mkv, avi, etc.).
- Test with different chunk durations and sizes.
- Test with invalid inputs to ensure robust error handling.

---

## 9. Documentation
- Create a `README.md` with:
  - Installation instructions
  - Usage examples:
    ```sh
    # Split into 5-minute chunks
    go run cmd/video_split.go --input=input.mp4 --output=./chunks --duration=5m

    # Split by size (100MB per chunk)
    go run cmd/video_split.go --input=input.mp4 --output=./chunks --size=100M
    ```
  - Notes on FFmpeg requirements and output file naming.

---

## 10. Notes
- Ensure only one chunking method is used per run (duration or size).
- Output directory should be created if it does not exist.
- Consider cross-platform compatibility (Windows, macOS, Linux).
- Optionally, add logging for progress and errors. 