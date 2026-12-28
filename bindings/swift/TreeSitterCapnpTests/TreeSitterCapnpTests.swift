import XCTest
import SwiftTreeSitter
import TreeSitterCapnp

final class TreeSitterCapnpTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_capnp())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Cap'n Proto grammar")
    }
}
