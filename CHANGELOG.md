# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2024-05-20

### Added
- Initial release of fdfscli
- Support for file upload functionality
- Support for file download functionality
- Dual configuration mode (config file + command line parameters)
- Multi-platform build support via Makefile
- English and Chinese documentation
- Comprehensive error handling
- Unit test cases for core functionality

### Changed
- N/A

### Fixed
- N/A

## [1.1.0] - 2024-06-15

### Added
- Progress bar for file upload/download operations
- Support for large file streaming
- Additional configuration validation
- Improved error messages with troubleshooting hints

### Changed
- Optimized network timeout handling
- Enhanced tracker server connection retry logic
- Updated Makefile for faster builds

### Fixed
- Resolved issue with special characters in file names
- Fixed connection leak in error scenarios
- Corrected file extension detection for certain file types
