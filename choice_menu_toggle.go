package main

// A menu-filter event may dismiss only its own anchor, never a click
// on another choice, a menu entry or a keyboard event. MSG.pt uses
// signed screen coordinates, including monitors left of the primary.
func choiceMenuDismissClick(message uint32, anchor, hit uintptr, x,y,left,top,right,bottom int32)bool{
 return (message==0x0201||message==0x0203)&&anchor!=0&&hit==anchor&&x>=left&&x<right&&y>=top&&y<bottom
}

// WindowFromPoint receives POINT by value on Windows x64.
func choiceMenuPointWord(x,y int32)uint64{return uint64(uint32(x))|uint64(uint32(y))<<32}
