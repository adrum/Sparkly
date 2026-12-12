import Testing

@testable import SparkleyUpdater

@Test(arguments: [
    ("2", "10"),
    ("9", "10"),
    ("1.2.0", "1.10.0"),
    ("1.2.3", "1.2.4"),
    ("1.9", "1.10"),
    ("0", "1"),
])
func ordersNumerically(lower: String, higher: String) {
    #expect(BuildVersion(lower) < BuildVersion(higher))
    #expect(BuildVersion(higher) > BuildVersion(lower))
}

@Test func treatsMissingTrailingComponentsAsZero() {
    #expect(BuildVersion("1.2") == BuildVersion("1.2"))
    #expect(!(BuildVersion("1.2") < BuildVersion("1.2.0")))
    #expect(!(BuildVersion("1.2.0") < BuildVersion("1.2")))
}

@Test func recognizesNumericVersions() {
    #expect(BuildVersion("42").isNumeric)
    #expect(BuildVersion("1.2.3").isNumeric)
    #expect(!BuildVersion("nightly").isNumeric)
    #expect(!BuildVersion("1.2.beta").isNumeric)
    #expect(!BuildVersion("").isNumeric)
}

@Test func sortsUnorderableBelowAnythingNumeric() {
    #expect(BuildVersion("nightly") < BuildVersion("0"))
    #expect(BuildVersion("") < BuildVersion("1"))
}

@Test func comparesEqualToItself() {
    #expect(BuildVersion("42") == BuildVersion("42"))
    #expect(!(BuildVersion("42") < BuildVersion("42")))
}

/// The case the updater actually asks: is the feed's build newer than mine?
@Test func answersWhetherAFeedBuildIsNewer() {
    #expect(BuildVersion("42") > BuildVersion("38"))
    #expect(!(BuildVersion("38") > BuildVersion("42")))
    #expect(!(BuildVersion("42") > BuildVersion("42")))

    // A non-numeric CFBundleVersion must not read as "newer than everything".
    #expect(BuildVersion("42") > BuildVersion("dev"))
}
