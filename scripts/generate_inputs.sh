#!/usr/bin/env bash
# Generate list of inputs for Overleaf
# Usage: ./generate_inputs.sh > main.tex

# Target directory containing the generated briefs
DIR="Tex"

if [ ! -d "$DIR" ]; then
    echo "Directory $DIR does not exist." >&2
    exit 1
fi

# Iterate over all .tex files
for file in "$DIR"/*.tex; do
    # Extract filename without extension (e.g. Tex/foo.tex -> foo)
    filename=$(basename "$file" .tex)
    
    # Print the Latex command
    echo "\input{$DIR/$filename}"
done
