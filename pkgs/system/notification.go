package system

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func escapeForAppleScript(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	return strings.ReplaceAll(s, "\"", "\\\"")
}

func escapeForPowerShell(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func SendDesktopNotification(title, message string) error {
	switch runtime.GOOS {
	case "linux":
		return exec.Command("notify-send", title, message).Run()
	case "darwin":
		script := fmt.Sprintf("display notification \"%s\" with title \"%s\"", escapeForAppleScript(message), escapeForAppleScript(title))
		return exec.Command("osascript", "-e", script).Run()
	case "windows":
		script := fmt.Sprintf(
			"[void][Windows.UI.Notifications.ToastNotificationManager,Windows.UI.Notifications,ContentType=WindowsRuntime]; "+
				"$x = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02); "+
				"$t = $x.GetElementsByTagName('text'); "+
				"$t.Item(0).AppendChild($x.CreateTextNode('%s')) | Out-Null; "+
				"$t.Item(1).AppendChild($x.CreateTextNode('%s')) | Out-Null; "+
				"[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('Nagare').Show([Windows.UI.Notifications.ToastNotification]::new($x))",
			escapeForPowerShell(title), escapeForPowerShell(message))
		return exec.Command("powershell", "-NoProfile", "-Command", script).Run()
	default:
		return fmt.Errorf("not support OS: %s", runtime.GOOS)
	}
}
