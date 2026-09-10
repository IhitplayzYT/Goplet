# Goplet

A terminal-based autocomplete tool built with Go, featuring a Trie data structure for efficient word suggestion and frequency-based ranking.

## Why Goplet?

Goplet provides a fast, interactive terminal interface for searching and autocompleting words from custom dictionaries. It's particularly useful for:

- Quick word lookup and autocomplete from large word lists
- Building custom vocabulary-based search tools
- Learning and experimenting with Trie data structures
- Terminal-based productivity workflows

## Features

- **Trie-based Autocomplete**: Efficient prefix search with O(L) complexity where L is word length
- **Frequency Tracking**: Words are ranked by usage frequency for smarter suggestions
- **Custom Dictionaries**: Load words from files or directories
- **Interactive TUI**: Beautiful terminal interface built with Bubbletea
- **Keyboard Navigation**: Intuitive controls for navigating suggestions
- **Batch Operations**: Support for inserting multiple words at once
- **Persistence**: Save and load Trie structures to/from disk

## Dependencies

- Go 1.26.1 or higher
- [github.com/charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) v1.3.10 - TUI framework
- [github.com/charmbracelet/bubbles](https://github.com/charmbracelet/bubbles) v1.0.0 - TUI components

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/IhitplayzYT/Goplet.git
cd Goplet

# Build the project
go build

# Run the binary
./main
```

### Using Go Install

```bash
go install github.com/IhitplayzYT/Goplet@latest
```

## Usage

### Basic Usage

Run Goplet with a dictionary file:

```bash
./main dict/en.dict
```

Or with multiple dictionaries:

```bash
./main dict/en.dict /path/to/other.dict
```

### Command Line Options

- `--idir=<path>` or `<path>`: Specify dictionary file or directory path
- `-d` or `--debug`: Enable debug mode to print internal state
- `~` expansion: Paths starting with `~` will be expanded to home directory

### Examples

**Using the included English dictionary:**
```bash
./main dict/en.dict
```

**Using a custom dictionary file:**
```bash
./main --idir=/path/to/custom.dict
```

**Loading multiple dictionaries:**
```bash
./main dict/en.dict ~/mywords.dict /usr/share/dict/words
```

**Debug mode:**
```bash
./main -d dict/en.dict
```

**Loading all dictionary files from a directory:**
```bash
./main --idir=/path/to/dict/folder
```

## Interactive Controls

Once running, use the following keyboard controls:

- **Type**: Enter your search prefix
- **↑ / ↓**: Navigate through suggestions
- **TAB**: Autocomplete with the selected suggestion
- **ENTER**: Submit the current word (increments frequency)
- **CTRL+C**: Quit the application

## Dictionary Format

Dictionary files should contain one word per line:

```
apple
banana
cherry
date
elderberry
```

Words are automatically converted to lowercase when loaded.

## Project Structure

```
Goplet/
├── main.go          # Entry point and CLI argument parsing
├── Trie.go          # Trie data structure implementation
├── helper.go        # Helper functions and CLI utilities
├── loop.go          # TUI model and event handling
├── dict/
│   └── en.dict      # English dictionary file
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
└── README.md        # This file
```

## Trie API

The project includes a comprehensive Trie implementation with the following methods:

### Core Operations
- `NewTrie()` - Create a new Trie
- `insert(word)` - Insert a single word
- `insert_all(words)` - Insert multiple words
- `search(word)` - Check if a word exists
- `delete(word)` - Delete a word

### Autocomplete
- `Autocomplete(prefix)` - Get all words with given prefix
- `Autocomplete_top_N(prefix, k)` - Get top K words by frequency
- `starts_with(prefix)` - Check if any words start with prefix
- `LongestPrefix(s)` - Find the longest word that isa prefix of s

### Frequency Tracking
- `incr_freq(word)` - Increment word frequency
- `set_freq(word, freq)` - Set word frequency

### Utilities
- `CountWords()` - Count total words in Trie
- `CountPrefix(prefix)` - Count words with given prefix
- `Save(path)` - Save Trie to disk
- `LoadTrie(path)` - Load Trie from disk

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o goplet
```

### Cross-compilation

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o goplet-linux

# macOS
GOOS=darwin GOARCH=amd64 go build -o goplet-macos

# Windows
GOOS=windows GOARCH=amd64 go build -o goplet.exe
```

## License

This project is licensed under the terms specified in the LICENSE file.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
