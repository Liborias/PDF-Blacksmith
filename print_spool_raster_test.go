package main

import (
 "bytes"
 "encoding/binary"
 "hash/crc32"
 "image"
 "image/png"
 "testing"
)
func TestPrintSpoolBitmapBounds(t *testing.T){
 for _,p:=range [][2]int{{1,1},{4096,4096},{4096,1},{1,4096}}{if !validPrintSpoolBitmap(p[0],p[1]){t.Fatal(p)}}
 for _,p:=range [][2]int{{0,1},{1,0},{-1,2},{4097,1},{1,4097},{1<<30,1<<30}}{if validPrintSpoolBitmap(p[0],p[1]){t.Fatal(p)}}
}
func TestPrintSpoolPNGHeader(t *testing.T){
 var buf bytes.Buffer
 if err:=png.Encode(&buf,image.NewRGBA(image.Rect(0,0,2,2)));err!=nil{t.Fatal(err)}
 if !validPrintSpoolPNG(buf.Bytes()){t.Fatal("valid PNG rejected")}
 if validPrintSpoolPNG([]byte("not png")){t.Fatal("invalid PNG accepted")}
 oversized:=append([]byte(nil),buf.Bytes()...)
 binary.BigEndian.PutUint32(oversized[16:20],4097)
 binary.BigEndian.PutUint32(oversized[29:33],crc32.ChecksumIEEE(oversized[12:29]))
 if validPrintSpoolPNG(oversized){t.Fatal("oversized header accepted")}
}
