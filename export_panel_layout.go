package main

// Full-width rows use the same logical coordinates as the other property
// panels. The existing row compactor removes gaps after context filtering.
func exportParameterRow(top, index int) (x, y, w int) { return 16, top + 56*index, 298 }

type exportPanelVisibility struct{
 color,manual,press,custom,gray,grayCustom,explicitK,outline,raster bool
 parameters [6]bool
}
func exportPanelVisible(c exportUIContext,key,grayProfile string)exportPanelVisibility{
 return exportPanelVisibility{
  color:c.manual||c.press,manual:c.manual,press:c.press,custom:c.valid&&key=="custom",
  gray:c.gray,grayCustom:c.gray&&grayProfile=="custom",explicitK:c.explicitK,
  outline:c.outlineAllowed,raster:c.rasterAllowed,parameters:c.parameters,
 }
}
