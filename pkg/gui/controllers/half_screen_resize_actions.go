package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type HalfScreenResizeActions struct {
	c *ControllerCommon
}

func NewHalfScreenResizeActions(c *ControllerCommon) *HalfScreenResizeActions {
	return &HalfScreenResizeActions{c: c}
}

// IncreaseMainPanelSize increases the main panel size multiplier in half screen mode
func (self *HalfScreenResizeActions) DecreaseMainPanelSize() error {
	currentMultiplier := self.c.State().GetRepoState().GetHalfScreenMainPanelMultiplier()
	newMultiplier := currentMultiplier + 0.5 // Increase by 0.5

	// Cap at reasonable maximum
	if newMultiplier > 5.0 {
		newMultiplier = 5.0
	}

	self.c.State().GetRepoState().SetHalfScreenMainPanelMultiplier(newMultiplier)

	// Refresh the UI to apply the new layout
	self.c.Refresh(types.RefreshOptions{Mode: types.SYNC})
	return nil
}

// DecreaseMainPanelSize decreases the main panel size multiplier in half screen mode
func (self *HalfScreenResizeActions) IncreaseMainPanelSize() error {
	currentMultiplier := self.c.State().GetRepoState().GetHalfScreenMainPanelMultiplier()
	newMultiplier := currentMultiplier - 0.5 // Decrease by 0.5

	// Cap at reasonable minimum
	if newMultiplier < 0.5 {
		newMultiplier = 0.5
	}

	self.c.State().GetRepoState().SetHalfScreenMainPanelMultiplier(newMultiplier)

	// Refresh the UI to apply the new layout
	self.c.Refresh(types.RefreshOptions{Mode: types.SYNC})
	return nil
}
