package main

import (
 "errors"
 "fmt"
 "reflect"
 "testing"
)

func TestPrintNUpSpoolPlan(t *testing.T){
 m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
 for _,n:=range []int{1,2,4,6,9,16}{
  dims:=make([][2]float64,n+1)
  for i:=range dims{dims[i]=[2]float64{595,842}}
  plan,ok:=planPrintNUp(m,dims,printScaleSettings{},n)
  placements,ok2:=printPlanPlacements(plan,len(dims))
  if !ok||!ok2||!validPrintSpoolPlan(m,plan,placements,len(dims)){t.Fatal(n)}
  changed:=append([]printPlacement(nil),placements...);changed[0].x++
  if validPrintSpoolPlan(m,plan,changed,len(dims)){t.Fatal("different projection",n)}
  cell:=&plan.sides[0].cells[0]
  original:=*cell
  cell.index=1
  if validPrintSpoolPlan(m,plan,placements,len(dims)){t.Fatal("wrong index",n)}
  *cell=original;cell.bounds.right--
  if validPrintSpoolPlan(m,plan,placements,len(dims)){t.Fatal("wrong cell",n)}
  *cell=original
  plan.sides[0].cells=nil
  if validPrintSpoolPlan(m,plan,placements,len(dims)){t.Fatal("empty side",n)}
 }
 for _,settings:=range []printScaleSettings{{mode:printScaleFit},{mode:printScaleActual},{mode:printScaleCustom,percent:200}}{
  plan,ok:=planPrintNUp(m,[][2]float64{{595,842}},settings,1)
  p,ok2:=printPlanPlacements(plan,1)
  if !ok||!ok2||!validPrintSpoolPlan(m,plan,p,1){t.Fatal("one-up compatibility",settings)}
 }
}
func TestPrintNUpSpoolSequence(t *testing.T){
 plan:=printNUpPlan{sides:[]printNUpSide{{cells:[]printNUpCell{{index:0},{index:1},{index:2},{index:3}}},{cells:[]printNUpCell{{index:4}}}}}
 expected:=[]string{"r0","start","d0","r1","d1","r2","d2","r3","d3","end","r4","start","d4","end"}
 stop:=errors.New("injected failure")
 for _,failure:=range append([]string{""},expected...){
  var events []string
  emit:=func(e string)error{events=append(events,e);if e==failure{return stop};return nil}
  err:=runPrintSpoolSides(plan,func()bool{return true},
   func(c printNUpCell)(int,error){return c.index,emit(fmt.Sprintf("r%d",c.index))},
   func()error{return emit("start")},
   func(c printNUpCell,v int)error{if c.index!=v{t.Fatal("wrong bitmap")};return emit(fmt.Sprintf("d%d",v))},
   func()error{return emit("end")})
  want:=expected
  if failure!=""{for i,e:=range expected{if e==failure{want=expected[:i+1];break}}}
  if !reflect.DeepEqual(events,want)||((failure!="")!=(err==stop)){t.Fatal(failure,events,err)}
 }
}
func TestPrintNUpSpoolSourceChange(t *testing.T){
 plan:=printNUpPlan{sides:[]printNUpSide{{cells:[]printNUpCell{{index:0},{index:1}}}}}
 for _,at:=range []string{"render","start","draw","end"}{
  current:=true
  var events []string
  emit:=func(e string)error{events=append(events,e);if e==at{current=false};return nil}
  err:=runPrintSpoolSides(plan,func()bool{return current},
   func(c printNUpCell)(int,error){return c.index,emit("render")},
   func()error{return emit("start")},
   func(c printNUpCell,v int)error{return emit("draw")},
   func()error{return emit("end")})
  if err==nil||events[len(events)-1]!=at{t.Fatal(at,events,err)}
 }
}
