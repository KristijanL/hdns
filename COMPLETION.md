# Shell Autocompletion for hdns

The hdns CLI supports intelligent autocompletion for all major shells. This guide will help you set up autocompletion for your shell.

## Features

The autocompletion provides:

- **Command completion**: Complete commands and subcommands
- **Context names**: Complete context names for `hdns context use/delete`
- **Zone names and IDs**: Complete zone names and IDs for zone operations
- **Record IDs**: Complete record IDs for record operations  
- **Record types**: Complete DNS record types (A, AAAA, CNAME, MX, etc.)
- **Flag completion**: Complete flag values like `--zone-name` and `--zone-id`
- **Descriptions**: Show helpful descriptions for completions

## Installation

### 1. Generate Completion Script

First, generate the completion script for your shell:

#### Bash
```bash
# Generate completion script
hdns completion bash > ~/.hdns-completion.bash

# Add to your .bashrc or .bash_profile
echo 'source ~/.hdns-completion.bash' >> ~/.bashrc
```

#### Zsh  
```bash
# Generate completion script
hdns completion zsh > ~/.hdns-completion.zsh

# Add to your .zshrc
echo 'source ~/.hdns-completion.zsh' >> ~/.zshrc
```

#### Fish
```bash
# Generate and install completion
hdns completion fish > ~/.config/fish/completions/hdns.fish
```

#### PowerShell
```powershell
# Generate completion script
hdns completion powershell > hdns-completion.ps1

# Add to your PowerShell profile
Add-Content $PROFILE ". $(pwd)/hdns-completion.ps1"
```

### 2. Reload Your Shell

After adding the completion script to your shell configuration:

```bash
# Bash
source ~/.bashrc

# Zsh  
source ~/.zshrc

# Fish - restart your shell or run:
fish -c "source ~/.config/fish/config.fish"

# PowerShell - restart or run:
. $PROFILE
```

## Alternative Installation Methods

### System-wide Installation (Linux/macOS)

#### Bash (system-wide)
```bash
# Install system-wide (requires sudo)
sudo hdns completion bash > /etc/bash_completion.d/hdns
```

#### Zsh (system-wide)  
```bash
# Install to system completion directory
sudo mkdir -p /usr/local/share/zsh/site-functions
sudo hdns completion zsh > /usr/local/share/zsh/site-functions/_hdns
```

### Package Manager Integration

#### Homebrew (macOS/Linux)
If you distribute via Homebrew, completions will be automatically installed.

#### APT/RPM Packages
Include completion files in your package:
- Bash: `/usr/share/bash-completion/completions/hdns`
- Zsh: `/usr/share/zsh/site-functions/_hdns`

## Usage Examples

Once installed, you can use tab completion:

### Context Management
```bash
hdns context use <TAB>                  # Lists available contexts
hdns context delete my-<TAB>            # Completes context names starting with "my-"
```

### Zone Operations  
```bash
hdns zone get <TAB>                     # Lists zone names and IDs with descriptions
hdns zone get example.<TAB>             # Completes zone names starting with "example."
hdns zone delete <TAB>                  # Lists zones for deletion
```

### Record Operations
```bash
hdns record create --type <TAB>          # Shows record types (A, AAAA, CNAME, etc.)
hdns record list --zone-name <TAB>      # Lists zone names
hdns record get --record-id <TAB>       # Lists record IDs with descriptions
```

### Flag Completion
```bash
hdns record list --zone-<TAB>           # Completes --zone-name and --zone-id
hdns record create --type A --name www --value 1.2.3.4 --<TAB> # Shows available flags
```

## Completion Features in Detail

### Dynamic Completions
- **Zone names/IDs**: Fetched from your active context in real-time
- **Record IDs**: Shows record type, name, and value for context
- **Context names**: Shows which context is currently active
- **Record types**: Includes descriptions (e.g., "A    IPv4 address")

### Smart Filtering
- Completions are filtered based on what you've already typed
- Case-insensitive matching
- Partial string matching

### Error Handling
- Gracefully handles API errors (falls back to no completions)
- Works offline for static completions (record types, flags)
- No completion when no active context is set

## Troubleshooting

### Completions Not Working

1. **Check if completion script is loaded**:
   ```bash
   # Bash
   type _hdns >/dev/null 2>&1 && echo "Loaded" || echo "Not loaded"
   
   # Zsh
   which _hdns >/dev/null 2>&1 && echo "Loaded" || echo "Not loaded"
   ```

2. **Verify hdns is in PATH**:
   ```bash
   which hdns
   hdns --help
   ```

3. **Check shell configuration**:
   ```bash
   # Bash - check .bashrc
   grep hdns ~/.bashrc
   
   # Zsh - check .zshrc  
   grep hdns ~/.zshrc
   ```

4. **Regenerate completion script**:
   ```bash
   # If hdns was updated, regenerate completions
   hdns completion bash > ~/.hdns-completion.bash
   source ~/.bashrc
   ```

### Slow Completions

If completions are slow (due to API calls):

1. **Check your internet connection**
2. **Verify your API token is valid**:
   ```bash
   hdns context active
   hdns zone list  # Should work without errors
   ```
3. **Consider caching** (future feature)

### Completions Show Errors

If you see error messages during completion:

1. **Ensure you have an active context**:
   ```bash
   hdns context active
   ```

2. **Verify API connectivity**:
   ```bash
   hdns zone list
   ```

3. **Check API token permissions**

## Advanced Configuration

### Custom Completion Directory

If you want to organize completion scripts:

```bash
# Create custom directory
mkdir -p ~/.local/share/bash-completion/completions

# Generate completion
hdns completion bash > ~/.local/share/bash-completion/completions/hdns

# Add to .bashrc
echo 'source ~/.local/share/bash-completion/completions/hdns' >> ~/.bashrc
```

### Completion Debugging

To debug completion issues:

```bash
# Bash - enable completion debugging
export BASH_COMP_DEBUG_FILE=/tmp/bash_completion_debug
hdns zone get <TAB>  # Try completion
cat /tmp/bash_completion_debug

# Zsh - enable completion debugging  
export _COMP_DEBUG=1
hdns zone get <TAB>
```

## Shell-Specific Notes

### Bash
- Requires `bash-completion` package on most Linux distributions
- Works with Bash 4.0+ (default on macOS needs updating)

### Zsh
- Works out of the box with modern Zsh versions
- Supports rich descriptions and formatting

### Fish
- Excellent completion support with descriptions
- Automatically installs to user completion directory

### PowerShell
- Cross-platform support (Windows/Linux/macOS)
- Rich IntelliSense-style completions

## Getting Help

If you encounter issues with autocompletion:

1. Check this documentation
2. Verify your shell version compatibility
3. Test with a fresh shell session
4. Check the hdns GitHub repository for issues

## Future Enhancements

Planned completion improvements:
- **Caching**: Cache API responses for faster completions
- **Offline mode**: Work with cached data when offline
- **Custom completions**: User-defined completion extensions
- **Fuzzy matching**: More flexible string matching