package main

// Pure routing contract for the existing native pointer dispatcher.
// The caller resolves the local reader and verified hit before routing.
// No second window hook or competing capture owner is introduced.
type layoutGuideEvent uint8
const (
 guideDown layoutGuideEvent=iota
 guideMove
 guideUp
 guideRight
 guideCancel
)
type layoutGuideRoute uint8
const (
 guidePass layoutGuideRoute=iota
 guideConsume
 guideStartCreation
 guideStartExisting
 guideSelectLocked
 guideContext
 guideContinue
 guideFinish
 guideAbort
)
type layoutGuideInput struct {
 event layoutGuideEvent
 enabled,blocked,owned,foreignGesture bool
 validReader,validPage,corner,strip bool
 hit,locked bool
}
func routeLayoutGuideInput(i layoutGuideInput) layoutGuideRoute {
 // An already owned gesture receives its release/cancel exclusively.
 // Busy/modal/reader invalidation cancels it rather than transferring it.
 if i.owned{
  if i.event==guideCancel||!i.enabled||i.blocked||!i.validReader||i.foreignGesture{return guideAbort}
  switch i.event{
  case guideMove:return guideContinue
  case guideUp:return guideFinish
  default:return guideConsume
  }
 }
 if !i.enabled||i.blocked||i.foreignGesture||!i.validReader||i.corner{return guidePass}
 switch i.event{
 case guideDown:
  if i.strip&&i.validPage&&!i.locked{return guideStartCreation}
  if i.validPage&&i.hit{
   if i.locked{return guideSelectLocked}
   return guideStartExisting
  }
 case guideRight:
  if i.validPage&&i.hit&&!i.strip{return guideContext}
 }
 return guidePass
}
