# Power CLI Commands

## Git Commands

### Setting up
- `power mount` - print shell functions needed for easier use
  🌠

### Branch Management
- `power del` - delete branch
  🪄...💥

- `power del!` - delete branch force
  💣...💥

- `power go master` - checkout to master branch
  🛫...🛬

- `power go <branch name>` - checkout to branch
  🛫...🛬

- `power go! <branch name>` - checkout to branch or create branch if not exists
  🛫.🏗️.🛬 (if branch was created)
  🛫...🛬 (if branch existed)

## Environment Setup

- `power up <env>` - adds environment for <env>
  🪄...🌟

## Configuration Management

- `power sync` - syncs configs
  📖...👌

- `power show` - shows version, envs, cdir, ls -l
  🔎

## Directory Navigation

- `power jump` - move cdir to default path
  🗺️

- `power jump <shortcut name>` - move cdir to shortcut path
  🗺️

## Custom Commands

- `power run <command>` - run a custom command
  📝...✅
