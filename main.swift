import Foundation

enum MedianError: LocalizedError {
    case emptyInput
    case invalidNumber(Double)

    var errorDescription: String? {
        switch self {
        case .emptyInput:
            return "数値が入力されていません"
        case .invalidNumber(let value):
            return "不正な数値（NaNまたは無限大）が含まれています: \(value)"
        }
    }
}

func median(_ numbers: [Double]) throws -> Double {
    guard !numbers.isEmpty else {
        throw MedianError.emptyInput
    }

    for value in numbers where !value.isFinite {
        throw MedianError.invalidNumber(value)
    }

    let sorted = numbers.sorted()
    let mid = sorted.count / 2

    if sorted.count % 2 == 1 {
        return sorted[mid]
    } else {
        return (sorted[mid - 1] + sorted[mid]) / 2.0
    }
}

func parseNumbers(from strings: [String]) throws -> [Double] {
    var result: [Double] = []
    for raw in strings {
        for token in raw.split(whereSeparator: { $0.isWhitespace || $0 == "," }) {
            let trimmed = String(token)
            if trimmed.isEmpty { continue }
            guard let value = Double(trimmed) else {
                throw NSError(
                    domain: "InputError",
                    code: 1,
                    userInfo: [NSLocalizedDescriptionKey: "無効な数値です: \(trimmed)"]
                )
            }
            result.append(value)
        }
    }
    return result
}

let cliArgs = Array(CommandLine.arguments.dropFirst())
var inputStrings: [String] = []

if !cliArgs.isEmpty {
    inputStrings = cliArgs
} else {
    while let line = readLine() {
        inputStrings.append(line)
    }
}

do {
    let numbers = try parseNumbers(from: inputStrings)
    let med = try median(numbers)
    print(med)
} catch {
    fputs("\(error.localizedDescription)\n", stderr)
    exit(1)
}
