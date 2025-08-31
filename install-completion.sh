#!/bin/bash

# hdns Shell Completion Installation Script
# Automatically detects your shell and installs completion

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Print colored output
print_info() {
    echo -e "${BLUE}INFO:${NC} $1"
}

print_success() {
    echo -e "${GREEN}SUCCESS:${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}WARNING:${NC} $1"
}

print_error() {
    echo -e "${RED}ERROR:${NC} $1"
}

# Detect current shell
detect_shell() {
    if [ -n "$ZSH_VERSION" ]; then
        echo "zsh"
    elif [ -n "$BASH_VERSION" ]; then
        echo "bash"
    elif [ -n "$FISH_VERSION" ]; then
        echo "fish"
    else
        # Try to detect from $SHELL
        case "$SHELL" in
            */zsh)
                echo "zsh"
                ;;
            */bash)
                echo "bash"
                ;;
            */fish)
                echo "fish"
                ;;
            *)
                echo "unknown"
                ;;
        esac
    fi
}

# Check if hdns is available
check_hdns() {
    if ! command -v hdns >/dev/null 2>&1; then
        print_error "hdns command not found in PATH"
        print_info "Please ensure hdns is installed and available in your PATH"
        exit 1
    fi
    
    print_success "Found hdns: $(which hdns)"
}

# Install completion for bash
install_bash_completion() {
    local completion_file="$HOME/.hdns-completion.bash"
    local rc_file="$HOME/.bashrc"
    
    # Use .bash_profile on macOS if .bashrc doesn't exist
    if [[ "$OSTYPE" == "darwin"* ]] && [[ ! -f "$rc_file" ]]; then
        rc_file="$HOME/.bash_profile"
    fi
    
    print_info "Installing bash completion..."
    
    # Generate completion script
    hdns completion bash > "$completion_file"
    print_success "Generated completion script: $completion_file"
    
    # Add source command to rc file if not already present
    if ! grep -q "hdns-completion.bash" "$rc_file" 2>/dev/null; then
        echo "" >> "$rc_file"
        echo "# hdns completion" >> "$rc_file"
        echo "source '$completion_file'" >> "$rc_file"
        print_success "Added completion source to $rc_file"
    else
        print_warning "Completion already configured in $rc_file"
    fi
    
    print_info "Run 'source $rc_file' or restart your shell to enable completion"
}

# Install completion for zsh
install_zsh_completion() {
    local completion_file="$HOME/.hdns-completion.zsh"
    local rc_file="$HOME/.zshrc"
    
    print_info "Installing zsh completion..."
    
    # Generate completion script
    hdns completion zsh > "$completion_file"
    print_success "Generated completion script: $completion_file"
    
    # Add source command to .zshrc if not already present
    if ! grep -q "hdns-completion.zsh" "$rc_file" 2>/dev/null; then
        echo "" >> "$rc_file"
        echo "# hdns completion" >> "$rc_file"
        echo "source '$completion_file'" >> "$rc_file"
        print_success "Added completion source to $rc_file"
    else
        print_warning "Completion already configured in $rc_file"
    fi
    
    print_info "Run 'source $rc_file' or restart your shell to enable completion"
}

# Install completion for fish
install_fish_completion() {
    local completion_dir="$HOME/.config/fish/completions"
    local completion_file="$completion_dir/hdns.fish"
    
    print_info "Installing fish completion..."
    
    # Create completions directory if it doesn't exist
    mkdir -p "$completion_dir"
    
    # Generate completion script
    hdns completion fish > "$completion_file"
    print_success "Generated completion script: $completion_file"
    
    print_info "Fish completion installed. Restart fish or run 'source ~/.config/fish/config.fish'"
}

# Install completion for PowerShell
install_powershell_completion() {
    print_info "Installing PowerShell completion..."
    print_warning "PowerShell completion requires manual setup:"
    echo ""
    echo "  1. Generate completion script:"
    echo "     hdns completion powershell > hdns-completion.ps1"
    echo ""
    echo "  2. Add to your PowerShell profile:"
    echo "     Add-Content \$PROFILE \". \$(pwd)/hdns-completion.ps1\""
    echo ""
    echo "  3. Restart PowerShell"
}

# Main installation function
main() {
    echo "hdns Shell Completion Installation"
    echo "=================================="
    echo ""
    
    # Check if hdns is available
    check_hdns
    
    # Detect shell
    local shell=$(detect_shell)
    print_info "Detected shell: $shell"
    
    # Allow user to override shell detection
    if [[ $# -gt 0 ]]; then
        shell="$1"
        print_info "Using specified shell: $shell"
    fi
    
    # Install completion based on shell
    case "$shell" in
        bash)
            install_bash_completion
            ;;
        zsh)
            install_zsh_completion
            ;;
        fish)
            install_fish_completion
            ;;
        powershell|pwsh)
            install_powershell_completion
            ;;
        *)
            print_error "Unsupported shell: $shell"
            print_info "Supported shells: bash, zsh, fish, powershell"
            print_info "Usage: $0 [shell]"
            exit 1
            ;;
    esac
    
    echo ""
    print_success "Completion installation complete!"
    print_info "You can now use tab completion with hdns commands"
    
    # Show some examples
    echo ""
    echo "Try these examples (after restarting your shell):"
    echo "  hdns context <TAB>              # Complete context subcommands"
    echo "  hdns zone get <TAB>             # Complete zone names and IDs"
    echo "  hdns record create <TAB>        # Complete record types"
    echo "  hdns record list --zone-<TAB>   # Complete flag names"
    echo ""
}

# Run main function with all arguments
main "$@"