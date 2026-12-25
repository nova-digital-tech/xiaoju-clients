// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Nearby",
    platforms: [.macOS(.v13), .iOS(.v16)],
    products: [.library(name: "Nearby", type: .dynamic, targets: ["Nearby"])],
    dependencies: [],
    targets: [
        .target(name: "Nearby"),
    ],
    swiftLanguageModes: [.v5]
)
