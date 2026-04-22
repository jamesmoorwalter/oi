package shell

import (
	"fmt"
	"strings"
)

func GenerateWrapper(shellName, oiPath string) (string, error) {

	switch strings.ToLower(shellName) {
	case "zsh", "bash":
		return fmt.Sprintf(`
oi() {
  # oi-wrapper-v2 (Absolute Path Fix)
  local _oi_result
  _oi_result="$(%s "$@")"
  local _oi_exit_code=$?
  if [ $_oi_exit_code -eq 0 ] && [ -n "$_oi_result" ]; then
    if [ -d "$_oi_result" ]; then
      # Hook-Safe CD: Bypasses aliases and chpwd hooks to avoid double-LS
      if [ -n "$ZSH_VERSION" ]; then
        local -a chpwd_functions
        chpwd_functions=()
        builtin cd "$_oi_result"
      else
        builtin cd "$_oi_result"
      fi
    elif [[ "$_oi_result" == OPEN:* ]]; then
      # Format: OPEN:<app>:<path> — f3- preserves colons in path
      local _oi_app=$(echo "$_oi_result" | /usr/bin/cut -d: -f2)
      local _oi_target=$(echo "$_oi_result" | /usr/bin/cut -d: -f3-)
      /usr/bin/open -a "$_oi_app" "$_oi_target"
    else
      printf "%%s\n" "$_oi_result"
    fi
  elif [ $_oi_exit_code -eq 0 ]; then
    :
  else
    return $_oi_exit_code
  fi
}
`, oiPath), nil
	case "fish":
		return fmt.Sprintf(`
function oi
    set -l result (%s $argv)
    set -l exit_code $status
    if test $exit_code -eq 0; and test -n "$result"
        if test -d "$result"
            cd "$result"
        else if string match -q "OPEN:*" "$result"
            set -l _oi_parts (string split ":" "$result")
            set -l _oi_app $_oi_parts[2]
            set -l _oi_target (string join ":" $_oi_parts[3..-1])
            /usr/bin/open -a "$_oi_app" "$_oi_target"
        else
            printf "%%s\n" "$result"
        end
    else
        return $exit_code
    end
end
`, oiPath), nil
	case "powershell", "pwsh":
		return fmt.Sprintf(`
function oi {
    $result = & "%s" @args
    if ($LASTEXITCODE -eq 0 -and $result) {
        if (Test-Path -Path $result -PathType Container) {
            Set-Location $result
        } elseif ($result -like "OPEN:*") {
            $parts = $result.Split(":", 3)
            $app = $parts[1]
            $path = $parts[2]
            Start-Process -FilePath $path
            # Note: PowerShell 'open' is different, but Start-Process works or we use its own logic.
            # However, the user is on Mac, so 'open' command exists and is preferred if they use PWSH on Mac.
            # If they use it on Mac, 'open' is available.
            open -a "$app" "$path"
        } else {
            Write-Output $result
        }
    }
}
`, oiPath), nil
	default:
		return "", fmt.Errorf("unsupported shell: %s", shellName)
	}
}
