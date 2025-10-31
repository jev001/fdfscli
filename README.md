# fdfscli - FastDFS Command Line Client

A lightweight command-line client for FastDFS, implemented in pure Go without relying on third-party FastDFS libraries. It supports core functionalities like file upload and download with flexible configuration options.


## Core Features
- **Pure Go Implementation**: Uses only standard libraries and common CLI/config libraries
- **Dual Configuration Modes**: Supports both configuration files and command-line parameters
- **Core Functionality**: File upload and download operations
- **Cross-platform**: Works on Linux, macOS, Windows, and FreeBSD
- **Static Compilation**: Produces standalone binaries with no dependencies
- **Comprehensive Error Handling**: Detailed error messages for troubleshooting

## Installation

### From Source# Clone the repository
git clone https://github.com/jev001/fdfscli.git
cd fdfscli

# Build for your current platform
make

# Or build with a specific version
make VERSION=1.0.0
### Precompiled Binaries
Precompiled binaries for various platforms are available in the `dist` directory after building with `make`.

## Usage

### Basic Commands

#### Show Help# Show general help
fdfscli --help

# Show help for a specific command
fdfscli upload --help
fdfscli download --help
#### Upload a File# Upload using configuration file
fdfscli upload ./local-file.txt -c ./example.conf

# Upload using command-line parameters
fdfscli upload ./local-file.jpg -t 192.168.1.100:22122
#### Download a File# Download using configuration file
fdfscli download group1/M00/00/00/wKjIgF8xXXXAAAAAABcd123.jpg -c ./example.conf

# Download to a specific path
fdfscli download group1/M00/00/00/wKjIgF8xXXXAAAAAABcd123.jpg -t 192.168.1.100:22122 -o ./downloads/file.jpg
### Configuration

#### Configuration File
Create a configuration file (default: `fdfscli.conf`):# Tracker server address (required)
tracker_server = 192.168.1.100:22122

# Connection timeout in seconds (optional, default: 30)
connect_timeout = 30

# Network timeout in seconds (optional, default: 60)
network_timeout = 60
#### Configuration Priority
Command-line parameters take precedence over configuration file settings.

## Build Options

### Build for All Platformsmake all
### Build for Specific Platform# Format: make build PLATFORM="OS ARCH output_filename"
make build PLATFORM="linux amd64 fdfscli-linux-amd64"
make build PLATFORM="darwin arm64 fdfscli-macos-m1"
make build PLATFORM="windows amd64 fdfscli.exe"
### Run Testsmake test
### Clean Build Artifactsmake clean
## Troubleshooting

### Common Issues

#### Connection Errors
- **Error**: "failed to connect to tracker server"
  - Check if the tracker server address is correct
  - Verify network connectivity to the tracker server (port 22122)
  - Ensure firewall rules allow traffic to the tracker server

#### Timeout Errors
- **Error**: "context deadline exceeded"
  - Increase timeout values in configuration (`connect_timeout` and `network_timeout`)
  - Check network latency between client and server

#### Invalid File ID
- **Error**: "invalid file ID format"
  - Ensure file ID is in the format "group/filename" (e.g., "group1/M00/00/00/xxx")

#### Permission Issues
- **Error**: "permission denied"
  - Check file permissions for the local file being uploaded
  - Ensure the client has write permissions for the download directory

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Changelog

All notable changes are documented in the [CHANGELOG](CHANGELOG.md) file.
