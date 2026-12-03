import AppKit
import CoreText
func outer() -> CGPath {
    let p = CGMutablePath()
    p.move(to: CGPoint(x: 144, y: 220))
    p.addLine(to: CGPoint(x: 374, y: 220))
    p.addQuadCurve(to: CGPoint(x: 390, y: 228), control: CGPoint(x: 384, y: 220))
    p.addLine(to: CGPoint(x: 512, y: 346))
    p.addLine(to: CGPoint(x: 634, y: 228))
    p.addQuadCurve(to: CGPoint(x: 650, y: 220), control: CGPoint(x: 640, y: 220))
    p.addLine(to: CGPoint(x: 880, y: 220))
    p.addQuadCurve(to: CGPoint(x: 884, y: 228), control: CGPoint(x: 890, y: 220))
    p.addLine(to: CGPoint(x: 652, y: 501))
    p.addQuadCurve(to: CGPoint(x: 652, y: 523), control: CGPoint(x: 642, y: 512))
    p.addLine(to: CGPoint(x: 884, y: 796))
    p.addQuadCurve(to: CGPoint(x: 880, y: 804), control: CGPoint(x: 890, y: 804))
    p.addLine(to: CGPoint(x: 650, y: 804))
    p.addQuadCurve(to: CGPoint(x: 634, y: 796), control: CGPoint(x: 640, y: 804))
    p.addLine(to: CGPoint(x: 512, y: 678))
    p.addLine(to: CGPoint(x: 390, y: 796))
    p.addQuadCurve(to: CGPoint(x: 374, y: 804), control: CGPoint(x: 384, y: 804))
    p.addLine(to: CGPoint(x: 144, y: 804))
    p.addQuadCurve(to: CGPoint(x: 140, y: 796), control: CGPoint(x: 134, y: 804))
    p.addLine(to: CGPoint(x: 362, y: 523))
    p.addQuadCurve(to: CGPoint(x: 362, y: 501), control: CGPoint(x: 372, y: 512))
    p.addLine(to: CGPoint(x: 140, y: 228))
    p.addQuadCurve(to: CGPoint(x: 144, y: 220), control: CGPoint(x: 134, y: 220))
    p.closeSubpath()
    return p
}

let root = CommandLine.arguments[1]
func rounded(_ c: CGContext,_ x:CGFloat,_ y:CGFloat,_ w:CGFloat,_ h:CGFloat,_ r:CGFloat){c.addPath(CGPath(roundedRect:CGRect(x:x,y:y,width:w,height:h),cornerWidth:r,cornerHeight:r,transform:nil));c.fillPath()}
func line(_ c:CGContext,_ points:[CGPoint],_ width:CGFloat){c.setLineWidth(width);c.setLineCap(.round);c.setLineJoin(.round);c.beginPath();c.move(to:points[0]);for p in points.dropFirst(){c.addLine(to:p)};c.strokePath()}
func mark(_ c:CGContext,_ option:Int){
 c.setFillColor(NSColor(srgbRed: option == 0 ? 1 : 56/255,green:option == 0 ? 91/255 : 139/255,blue:option == 0 ? 43/255 : 1,alpha:1).cgColor);c.addPath(outer());c.fillPath()
 c.saveGState();c.addPath(outer());c.clip();c.setBlendMode(.clear);c.setFillColor(NSColor.black.cgColor);c.setStrokeColor(NSColor.black.cgColor)
 if option > 0 && option < 4 {let scale:CGFloat = [1,1.25,1.4,1.7][option];c.translateBy(x:512,y:512);c.scaleBy(x:scale,y:scale);c.translateBy(x:-512,y:-512)}
 if option == 0 {let p=CGMutablePath();p.move(to:CGPoint(x:394,y:390));p.addQuadCurve(to:CGPoint(x:426,y:372),control:CGPoint(x:394,y:354));p.addLine(to:CGPoint(x:614,y:490));p.addQuadCurve(to:CGPoint(x:614,y:534),control:CGPoint(x:650,y:512));p.addLine(to:CGPoint(x:426,y:652));p.addQuadCurve(to:CGPoint(x:394,y:634),control:CGPoint(x:394,y:670));p.closeSubpath();c.addPath(p);c.fillPath()}
 if option == 1 {rounded(c,414,482,60,60,10);rounded(c,550,482,60,60,10);line(c,[CGPoint(x:464,y:512),CGPoint(x:560,y:512)],22);c.beginPath();c.move(to:CGPoint(x:512,y:478));c.addLine(to:CGPoint(x:546,y:512));c.addLine(to:CGPoint(x:512,y:546));c.addLine(to:CGPoint(x:478,y:512));c.closePath();c.fillPath()}
 if option == 2 {line(c,[CGPoint(x:418,y:458),CGPoint(x:476,y:512),CGPoint(x:418,y:566)],28);line(c,[CGPoint(x:606,y:458),CGPoint(x:548,y:512),CGPoint(x:606,y:566)],28)}
 if option == 3 {line(c,[CGPoint(x:436,y:436),CGPoint(x:588,y:588)],20);line(c,[CGPoint(x:588,y:436),CGPoint(x:436,y:588)],20);rounded(c,476,476,72,72,12);for (x,y) in [(436.0,436.0),(588,436),(436,588),(588,588)]{rounded(c,x-20,y-20,40,40,7)}}

 if option >= 4 {let scale:CGFloat = [1.1,1.4,1.4][option-4];c.translateBy(x:512,y:512);c.scaleBy(x:scale,y:scale);c.translateBy(x:-512,y:-512)}
 if option == 4 {let p=CGMutablePath();p.move(to:CGPoint(x:420,y:436));p.addLine(to:CGPoint(x:546,y:436));p.addLine(to:CGPoint(x:620,y:504));p.addQuadCurve(to:CGPoint(x:620,y:520),control:CGPoint(x:628,y:512));p.addLine(to:CGPoint(x:546,y:588));p.addLine(to:CGPoint(x:420,y:588));p.addQuadCurve(to:CGPoint(x:402,y:570),control:CGPoint(x:402,y:588));p.addLine(to:CGPoint(x:402,y:454));p.addQuadCurve(to:CGPoint(x:420,y:436),control:CGPoint(x:402,y:436));p.closeSubpath();c.addPath(p);c.fillPath()}
 if option == 5 {line(c,[CGPoint(x:438,y:414),CGPoint(x:564,y:478),CGPoint(x:460,y:546),CGPoint(x:586,y:610)],52)}
 if option == 6 {for mirror in [false,true]{c.saveGState();if mirror {c.translateBy(x:1024,y:0);c.scaleBy(x:-1,y:1)};let p=CGMutablePath();p.move(to:CGPoint(x:410,y:424));p.addLine(to:CGPoint(x:494,y:500));p.addQuadCurve(to:CGPoint(x:494,y:524),control:CGPoint(x:506,y:512));p.addLine(to:CGPoint(x:410,y:600));p.addLine(to:CGPoint(x:410,y:540));p.addLine(to:CGPoint(x:440,y:512));p.addLine(to:CGPoint(x:410,y:484));p.closeSubpath();c.addPath(p);c.fillPath();c.restoreGState()}}
 c.restoreGState()
}
func render(_ name:String,_ w:Int,_ h:Int,_ draw:(CGContext)->Void){let c=CGContext(data:nil,width:w,height:h,bitsPerComponent:8,bytesPerRow:w*4,space:CGColorSpace(name:CGColorSpace.sRGB)!,bitmapInfo:CGImageAlphaInfo.premultipliedLast.rawValue)!;c.translateBy(x:0,y:CGFloat(h));c.scaleBy(x:1,y:-1);draw(c);let rep=NSBitmapImageRep(cgImage:c.makeImage()!);try! rep.representation(using:.png,properties:[:])!.write(to:URL(fileURLWithPath:root+"/"+name+".png"))}
for i in 4...6 {render(["","","","","m-gateway","n-transit","o-exchange"][i],1024,1024){c in mark(c,i)}}
render("relay-bold-mno",2000,700){c in
 c.setFillColor(NSColor(srgbRed:0.965,green:0.957,blue:0.937,alpha:1).cgColor);c.fill(CGRect(x:0,y:0,width:2000,height:700))
 for i in 0...3 {let x=CGFloat(30+i*500);c.setFillColor(NSColor(srgbRed:16/255,green:17/255,blue:22/255,alpha:1).cgColor);rounded(c,x,40,440,500,52);c.saveGState();c.translateBy(x:x,y:70);c.scaleBy(x:440/1024,y:440/1024);mark(c,i == 0 ? 0 : i+3);c.restoreGState();c.saveGState();c.translateBy(x:x+30,y:605);c.scaleBy(x:1,y:-1);let s=NSAttributedString(string:["App · Original","M · Gateway","N · Transit","O · Exchange"][i],attributes:[.font:NSFont.systemFont(ofSize:30,weight:.semibold),.foregroundColor:NSColor.black]);c.textMatrix = .identity;c.textPosition = .zero;CTLineDraw(CTLineCreateWithAttributedString(s),c);c.restoreGState()}
}
