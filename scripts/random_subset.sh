#!/usr/bin/env bash
# Usage: ./random_subset.sh [input_file] [output_file] [count]

INPUT="${1:-cases.csv}"
OUTPUT="${2:-random_cases.csv}"
COUNT="${3:-5}"

if [ ! -f "$INPUT" ]; then
    echo "Error: Input file $INPUT not found."
    exit 1
fi

# Extract header
head -n 1 "$INPUT" > "$OUTPUT"

# Shuffle rest and take N
tail -n +2 "$INPUT" | shuf | head -n "$COUNT" >> "$OUTPUT"

echo "Generated $OUTPUT with $COUNT random cases from $INPUT."
