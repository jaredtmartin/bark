package bark

import (
	_ "embed"

	"github.com/jaredtmartin/bolt-go"
)

//go:embed notifications.js
var script string

func Notifications() bolt.Element {
	return bolt.Fragment(
		bolt.Div("").Id("notifications").Class("fixed top-[100px] z-30 right-12 flex flex-col gap-2 text-white"),
		bolt.Script(script),
	)
}
func Notification(message, status string) bolt.Element {
	var statusClasses string
	switch status {
	case "error":
		statusClasses = "bg-red-100 border-red-400 text-red-700"
	case "warning":
		statusClasses = "bg-yellow-100 border-yellow-400 text-yellow-700"
	case "info":
		statusClasses = "bg-blue-100 border-blue-400 text-blue-700"
	default:
		statusClasses = "bg-green-100 border-green-400 text-green-700"
	}
	return bolt.Div("border px-4 py-3 rounded relative "+statusClasses,
		bolt.Span(message).Class("block sm:inline"),
	)
}
func SuccessNotification(message string) bolt.Element {
	return Notification(message, "success")
}
func ErrorNotification(message string) bolt.Element {
	return Notification(message, "error")
}
func InfoNotification(message string) bolt.Element {
	return Notification(message, "info")
}
func WarningNotification(message string) bolt.Element {
	return Notification(message, "warning")
}
