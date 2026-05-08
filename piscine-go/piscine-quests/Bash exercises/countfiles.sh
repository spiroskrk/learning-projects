#!/bin/bash
echo "$(find . \( -type d \) -o \( -type f \) | wc -l)"