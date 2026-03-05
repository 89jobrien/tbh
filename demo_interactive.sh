#!/bin/bash

# Demo script showing interactive CLI usage

echo "===== TBH Interactive CLI Demo ====="
echo ""
echo "This demo shows the interactive features of tbh."
echo ""
echo "Commands available:"
echo "  ./tbh init              # Interactive workspace creation"
echo "  ./tbh record timing     # Interactive metric recording"
echo ""
echo "You can also use non-interactive mode with flags:"
echo "  ./tbh init my-test --configs baseline,treatment"
echo "  ./tbh record timing --run path --tokens 1000 --duration 10.5"
echo ""
echo "Try running: ./tbh init"
echo "This will guide you through creating a workspace interactively."
