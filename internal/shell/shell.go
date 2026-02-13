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
  local result
  result="$(%s "$@")"
  local exit_code=$?
  if [ $exit_code -eq 0 ] && [ -n "$result" ]; then
    # Only cd if the output is a valid directory
    if [ -d "$result" ]; then
      cd "$result"
    else
      printf "%%s\n" "$result"
    fi
  elif [ $exit_code -eq 0 ]; then
    # Do nothing if exit code is 0 but result is empty (e.g. add/rm/list)
    :
  else
    return $exit_code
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
