#!/bin/bash
set -euo pipefail

# Usage: zip-gamepack.sh <pack-folder>
# Archives the contents of <pack-folder> into yyyy.mm.dd.whirligig.tar.gz in the current directory.
# Fails if the folder does not exist or does not contain content.yaml.

if [ "$#" -ne 1 ]; then
    echo "Usage: $0 <pack-folder>" >&2
    exit 1
fi

pack_dir=$1
output="$(pwd)/$(date +%Y.%m.%d).whirligig.tar.gz"

if [ ! -d "$pack_dir" ]; then
    echo "Error: '$pack_dir' is not a directory" >&2
    exit 1
fi

if [ ! -f "$pack_dir/content.yaml" ]; then
    echo "Error: content.yaml not found in '$pack_dir'" >&2
    exit 1
fi

(cd "$pack_dir" && tar -czf "$output" *)

echo "Created $output"
