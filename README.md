# Power CLI

A powerful command line tool for development workflow management, written in Go.

## Features

- **Git Branch Management**: Easy branch deletion, checkout, and creation with interactive selectors
- **Environment Setup**: Automated setup for Python (pip/poetry) and Docker environments
- **Configuration Management**: Sync and manage development configurations
- **Directory Navigation**: Quick navigation to common development paths

## Installation

### Prerequisites

- Go 1.21 or later
- Git (for git-related commands)
- Python (for pip/poetry environments)
- Docker (for docker environment setup)

### Build from Source

1. Clone the repository:
```bash
git clone <repository-url>
cd power
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build the application:
```bash
go build -o power
```

4. (Optional) Install to your system PATH:
```bash
# On Windows
copy power.exe C:\Windows\System32\

# On Linux/macOS
sudo cp power /usr/local/bin/
```

## Usage

Refer `commands.md` to full list of commands.

## Configuration

The CLI creates a configuration directory at `~/.power/` with a single configuration file:

```
~/.power/
└── config.yaml          # Configuration file with shortcuts and custom commands
```

An example configuration file (`example-config.yaml`) is provided to help you get started.

### Example Configuration

```yaml
# config.yaml
version: "1.0.0"
default_path: "/home/user/Projects"

# Default branch for 'power go' command (without arguments)
default_branch: "master"

# Path shortcuts for 'jump' command
shortcuts:
  projects: "/home/user/Projects"
  work: "/home/user/Work"
  temp: "/tmp"

# Environment configurations for 'power up' commands
environments:
  - name: "pip"
    env: "MY_SPECIAL"
    command: "echo 'pip_env_data'"

  - name: "poetry"
    env: "MY_SPECIAL"
    command: "echo 'poetry_env_data'"

  - name: "dock"
    env: "MY_SPECIAL"
    command: "echo 'docker_env_data'"

# Custom commands with shell scripts
custom_commands:
  - name: "status"
    description: "Show git status and current branch"
    script: "git status && echo 'Current branch:' && git branch --show-current"
  
  - name: "update"
    description: "Pull latest changes and update dependencies"
    script: "git pull && echo 'Updating dependencies...' && npm install"
  
  - name: "clean"
    description: "Clean build artifacts and temporary files"
    script: "rm -rf build/ dist/ node_modules/ .cache/ && echo 'Cleanup complete!'"
```

## Examples

### Complete Development Workflow

```bash
# 1. Set up pip environment
power up pip

# 2. Create and switch to a new feature branch
power go! feature-login

# 3. Show current status
power show

# 4. Validate configuration
power sync

# 5. Run custom commands
power run status
power run update

# 6. Switch back to default branch
power go

# 7. Delete the feature branch
power del
```

### Environment Variable Usage

```bash
# Set up different environments
power up pip      # Executes configured command and sets environment variable
power up poetry   # Executes configured command and sets environment variable
power up dock     # Executes configured command and sets environment variable

# Use the environment variable in your scripts
echo $MY_SPECIAL

# Customize environments in ~/.power/config.yaml
environments:
  - name: "pip"
    env: "MY_SPECIAL"
    command: "echo 'pip_env_data'"
```

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Troubleshooting

### Common Issues

1. **Git commands not working**: Ensure you're in a git repository
2. **Permission errors**: Check file permissions and ensure you have write access
3. **Command not found**: Verify the binary is in your PATH or use `./power` from the project directory

### Debug Mode

Run with verbose output to see detailed information:

```bash
power --help
power <command> --help
```

## Roadmap

- [ ] Add support for Node.js/npm environments
- [ ] Integrate with popular IDEs (VS Code, IntelliJ)
- [ ] Add project templates
- [ ] Support for cloud deployment configurations
- [ ] Plugin system for custom commands
