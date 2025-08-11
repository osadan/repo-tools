# Video Splitting Tool TODO List

## 1. Environment Setup
- [x] Install Go (High, Due: MM/DD)
- [x] Install FFmpeg (High, Due: MM/DD)
- [x] Ensure FFmpeg is in system PATH (High, Due: MM/DD)

## 2. Project Structure and Initialization
- [x] Create/verify cmd/ directory for CLI command (Medium, Due: MM/DD)
- [x] Create lib/videochunks/ directory for logic (Medium, Due: MM/DD)

## 3. Install Necessary Packages
- [x] Add required Go standard library imports (Medium, Due: MM/DD)
- [x] Evaluate/Install CLI parsing package (e.g., cobra) (Low, Due: MM/DD)

## 4. Test-Driven Development
- [x] Write unit tests in lib/videochunks/splitter_test.go (High, Due: MM/DD)
  - [x] Test FFmpeg command building for duration-based chunking
  - [x] Test FFmpeg command building for size-based chunking
  - [x] Test argument validation (missing/invalid)
  - [x] Test error handling and FFmpeg execution (mocked)

## 5. Development
- [x] Implement CLI command in cmd/video_split.go (High, Due: MM/DD)
  - [x] Parse --input, --output, --duration, --size flags
  - [ ] Add --preset flag for encoding presets (High, Due: MM/DD)
  - [x] Validate arguments and file/directory existence
  - [ ] Validate preset values (Web, Broadcast, Cinema) (High, Due: MM/DD)
  - [x] Call video chunking logic from lib/videochunks/
  - [x] Provide user feedback and error messages
- [x] Implement video chunking logic in lib/videochunks/splitter.go (High, Due: MM/DD)
  - [x] Build FFmpeg command for duration-based chunking
  - [x] Build FFmpeg command for size-based chunking
  - [ ] Implement preset configuration system (High, Due: MM/DD)
  - [ ] Add preset-specific FFmpeg parameters (High, Due: MM/DD)
  - [ ] Integrate libx264, aac, and reset_timestamps parameters (High, Due: MM/DD)
  - [x] Execute FFmpeg using os/exec
  - [x] Handle output file naming
  - [x] Export functions for CLI use

## 5.1. Preset Implementation
- [ ] Create VideoPreset struct with CRF, Preset, AudioBitrate fields (High, Due: MM/DD)
- [ ] Define Web preset (CRF: 23, Preset: medium, Audio: 128k) (High, Due: MM/DD)
- [ ] Define Broadcast preset (CRF: 20, Preset: slow, Audio: 192k) (High, Due: MM/DD)
- [ ] Define Cinema preset (CRF: 18, Preset: slower, Audio: 256k) (High, Due: MM/DD)
- [ ] Implement preset validation function (High, Due: MM/DD)
- [ ] Modify FFmpeg command building to use presets (High, Due: MM/DD)
- [ ] Maintain backward compatibility with copy mode (Medium, Due: MM/DD)

## 6. Error Handling
- [ ] Handle missing/invalid input file (High, Due: MM/DD)
- [ ] Handle invalid duration/size values (High, Due: MM/DD)
- [ ] Handle invalid preset values (High, Due: MM/DD)
- [ ] Handle FFmpeg execution errors (High, Due: MM/DD)
- [ ] Provide clear error messages (High, Due: MM/DD)

## 7. Testing
- [ ] Test with various video formats (mp4, mkv, avi, etc.) (Medium, Due: MM/DD)
- [ ] Test with different chunk durations and sizes (Medium, Due: MM/DD)
- [ ] Test with all three presets (Web, Broadcast, Cinema) (High, Due: MM/DD)
- [ ] Test preset validation with invalid values (Medium, Due: MM/DD)
- [ ] Test backward compatibility with copy mode (Medium, Due: MM/DD)
- [ ] Test with invalid inputs (Medium, Due: MM/DD)

## 8. Documentation
- [ ] Write README.md with installation and usage instructions (Low, Due: MM/DD)
- [ ] Add usage examples for all presets (Medium, Due: MM/DD)
- [ ] Document preset specifications and use cases (Medium, Due: MM/DD)
- [ ] Document FFmpeg requirements and output naming (Low, Due: MM/DD)
- [ ] Add preset performance and quality comparisons (Low, Due: MM/DD)

## 9. Review and Update
- [ ] Regularly review and update this TODO list during development (Ongoing) 