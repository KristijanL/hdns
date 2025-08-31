# hdns - Hetzner DNS CLI

A command-line interface for managing Hetzner DNS zones and records, inspired by the `hcloud` CLI tool. This tool provides the same familiar context management system as `hcloud` for managing API keys and switching between different accounts.

## Features

- **Context Management**: Similar to `hcloud`, manage multiple API keys and switch between them
- **Zone Management**: Create, list, get, and delete DNS zones
- **Record Management**: Create, list, get, and delete DNS records within zones
- **Familiar Interface**: Command structure inspired by `hcloud` for ease of use
- **Smart Autocompletion**: Intelligent tab completion for commands, zone names, record IDs, and DNS record types

## Installation

### Build from Source

1. Clone the repository:
   ```bash
   git clone https://github.com/KristijanL/hdns.git
   cd hdns
   ```

2. Build the binary:
   ```bash
   go build -o hdns ./cmd/hdns
   ```

3. (Optional) Move to your PATH:
   ```bash
   sudo mv hdns /usr/local/bin/
   ```

### Enable Shell Autocompletion (Recommended)

hdns supports intelligent autocompletion for commands, zone names, record IDs, and more.

#### Quick Installation
```bash
# Automatic installation (detects your shell)
./install-completion.sh

# Or specify your shell
./install-completion.sh zsh
```

#### Manual Installation
```bash
# Bash
hdns completion bash > ~/.hdns-completion.bash
echo 'source ~/.hdns-completion.bash' >> ~/.bashrc
source ~/.bashrc

# Zsh
hdns completion zsh > ~/.hdns-completion.zsh
echo 'source ~/.hdns-completion.zsh' >> ~/.zshrc
source ~/.zshrc

# Fish
hdns completion fish > ~/.config/fish/completions/hdns.fish

# PowerShell
hdns completion powershell > hdns-completion.ps1
Add-Content $PROFILE ". $(pwd)/hdns-completion.ps1"
```

For detailed autocompletion setup instructions, see [COMPLETION.md](COMPLETION.md).

## Getting Started

### 1. Get a Hetzner DNS API Token

First, you need to create an API token for Hetzner DNS:

1. Go to [Hetzner DNS Console](https://dns.hetzner.com/)
2. Navigate to Settings → API Tokens
3. Create a new API token
4. Copy the token (you'll need it for the next step)

### 2. Create a Context

Create a context to store your API token:

```bash
hdns context create my-dns-account abc123def456...
```

### 3. Set the Active Context

Set your newly created context as active:

```bash
hdns context use my-dns-account
```

You can verify the active context:

```bash
hdns context active
```

## Usage

### Context Management

The context system allows you to manage multiple Hetzner DNS accounts or API tokens:

```bash
# List all contexts
hdns context list

# Create a new context
hdns context create CONTEXT_NAME API_TOKEN

# Switch to a context
hdns context use CONTEXT_NAME

# Show active context
hdns context active

# Delete a context
hdns context delete CONTEXT_NAME

# Unset the active context
hdns context unset
```

### Zone Management

Manage your DNS zones:

```bash
# List all zones
hdns zone list

# Create a new zone
hdns zone create --name example.com

# Create a zone with custom TTL
hdns zone create --name example.com --ttl 3600

# Get zone information (by ID or name)
hdns zone get --zone-name example.com
hdns zone get --zone-id ZONE_ID

# Delete a zone (by ID or name)
hdns zone delete --zone-name example.com
hdns zone delete --zone-id ZONE_ID
```

### Record Management

Manage DNS records within your zones:

```bash
# List all records
hdns record list

# List records for a specific zone
hdns record list --zone-name example.com
hdns record list --zone-id ZONE_ID

# Create a new A record
hdns record create --type A --name www --value 1.2.3.4 --zone-name example.com

# Create a record with custom TTL
hdns record create --type A --name www --value 1.2.3.4 --zone-name example.com --ttl 3600

# Create other record types
hdns record create --type CNAME --name mail --value mail.example.com --zone-name example.com
hdns record create --type MX --name @ --value "10 mail.example.com" --zone-name example.com
hdns record create --type TXT --name @ --value "v=spf1 include:_spf.hetzner.com ~all" --zone-name example.com

# Get record information
hdns record get --record-id RECORD_ID

# Delete a record
hdns record delete --record-id RECORD_ID
```

## Command Structure

The CLI follows a hierarchical command structure:

```
hdns
├── context
│   ├── list
│   ├── create
│   ├── delete
│   ├── use
│   ├── active
│   └── unset
├── zone
│   ├── list
│   ├── create
│   ├── get
│   └── delete
└── record
    ├── list
    ├── create
    ├── get
    └── delete
```

## Examples

### Complete Workflow Example

```bash
# 1. Create and set up a context
hdns context create my-account abc123def456...
hdns context use my-account

# 2. Create a new zone
hdns zone create --name mydomain.com

# 3. Add some DNS records
hdns record create --type A --name @ --value 1.2.3.4 --zone-name mydomain.com
hdns record create --type A --name www --value 1.2.3.4 --zone-name mydomain.com
hdns record create --type CNAME --name mail --value mail.mydomain.com --zone-name mydomain.com
hdns record create --type MX --name @ --value "10 mail.mydomain.com" --zone-name mydomain.com

# 4. List all records for the zone
hdns record list --zone-name mydomain.com

# 5. Get detailed zone information
hdns zone get --zone-name mydomain.com
```

### Working with Multiple Contexts

```bash
# Create contexts for different accounts or projects
hdns context create production PROD_API_TOKEN
hdns context create staging STAGING_API_TOKEN

# Switch between contexts
hdns context use production
hdns zone list  # Lists zones for production account

hdns context use staging
hdns zone list  # Lists zones for staging account

# View all contexts
hdns context list
```

## Configuration

The CLI stores its configuration in `~/.config/hdns/`:

- `contexts.json`: Stores all configured contexts and their API tokens
- `active_context`: Stores the name of the currently active context

## API Reference

This tool uses the [Hetzner DNS API v1](https://dns.hetzner.com/api-docs/). All operations are performed through authenticated HTTPS requests to `https://dns.hetzner.com/api/v1/`.

## Error Handling

The CLI provides helpful error messages for common scenarios:

- No active context set
- Invalid API tokens
- Zone or record not found
- Network connectivity issues
- API rate limiting

## Security

- API tokens are stored locally in `~/.config/hdns/contexts.json`
- The CLI never logs or displays API tokens in command output
- File permissions are set to user-readable only (0644)

## Contributing

This project is built with Go and uses the following key dependencies:

- [Cobra](https://github.com/spf13/cobra) for CLI framework
- [Viper](https://github.com/spf13/viper) for configuration management

## License

freely distributed under the terms of the [Mozilla Public License Version 2.0](https://www.mozilla.org/en-US/MPL/2.0/)

## Support

For issues related to:
- The Hetzner DNS API: Check the [official API documentation](https://dns.hetzner.com/api-docs/)
- This CLI tool: Open an issue in this repository
