// Convert the approved blue Link bitmap into desktop icon container formats.
// Run from the repository root: swift scripts/generate-icons.swift
import AppKit
let root = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)
let fm = FileManager.default
let desktop = root.appendingPathComponent("deploy/desktop")
let native = root.appendingPathComponent("src/desktop-assets")
try fm.createDirectory(at: native, withIntermediateDirectories: true)
let source = NSImage(contentsOf: desktop.appendingPathComponent("relay-logo.png"))!
var rect = CGRect(origin: .zero, size: source.size)
let image = source.cgImage(forProposedRect: &rect, context: nil, hints: nil)!
let cs = CGColorSpace(name: CGColorSpace.sRGB)!
func png(_ size: Int, padded: Bool = false) -> Data {
    let ctx = CGContext(data: nil, width: size, height: size, bitsPerComponent: 8,
        bytesPerRow: size * 4, space: cs, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
    let edge = CGFloat(size), margin = padded ? edge * 0.06 : 0
    let bounds = CGRect(x: margin, y: margin, width: edge - margin * 2, height: edge - margin * 2)
    ctx.addPath(CGPath(roundedRect: bounds, cornerWidth: bounds.width * 0.18,
        cornerHeight: bounds.height * 0.18, transform: nil)); ctx.clip()
    ctx.interpolationQuality = .high; ctx.draw(image, in: bounds)
    return NSBitmapImageRep(cgImage: ctx.makeImage()!).representation(using: .png, properties: [:])!
}
try png(1024).write(to: desktop.appendingPathComponent("app_icon.png"))
try png(64).write(to: desktop.appendingPathComponent("status-icon.png"))
try png(256).write(to: root.appendingPathComponent("src/web/relay-icon.png"))
func be32(_ value: Int) -> Data { Data((0..<4).reversed().map { UInt8((value >> ($0 * 8)) & 255) }) }
var elements = Data()
for (type, size) in [("icp4",16),("icp5",32),("icp6",64),("ic07",128),("ic08",256),
                     ("ic09",512),("ic10",1024),("ic11",32),("ic12",64),("ic13",256),("ic14",512)] {
    let data = png(size, padded: true)
    elements.append(Data(type.utf8)); elements.append(be32(data.count + 8)); elements.append(data)
}
var icns = Data("icns".utf8); icns.append(be32(elements.count + 8)); icns.append(elements)
try icns.write(to: desktop.appendingPathComponent("AppIcon.icns"))
func le(_ value: Int, _ count: Int) -> [UInt8] { (0..<count).map { UInt8((value >> ($0 * 8)) & 255) } }
let sizes = [16, 24, 32, 48, 64, 128, 256], frames = sizes.map { png($0) }
var ico = Data(le(0, 2) + le(1, 2) + le(sizes.count, 2)), offset = 6 + 16 * sizes.count
for (size, frame) in zip(sizes, frames) {
    ico.append(contentsOf: [UInt8(size == 256 ? 0 : size), UInt8(size == 256 ? 0 : size), 0, 0])
    ico.append(contentsOf: le(1, 2) + le(32, 2) + le(frame.count, 4) + le(offset, 4)); offset += frame.count
}
for frame in frames { ico.append(frame) }
try ico.write(to: desktop.appendingPathComponent("app_icon.ico"))
try ico.write(to: native.appendingPathComponent("icon.ico"))
print("Generated Relay blue Link macOS, Windows, tray and web icons.")
