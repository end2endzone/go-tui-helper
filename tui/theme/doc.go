// Package theme defines the styles used to render panels and tables when they are focused or unfocused.
//
// Use NewTheme to get the default theme, then apply its styles to panels, for example:
//
//	t := theme.NewTheme()
//	panel.SetPanelStyle(t.FocusedPanel.BorderStyle)
//	panel.SetTitleStyle(t.FocusedPanel.TitleStyle)
package theme
