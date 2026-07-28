#!/bin/bash
VERSION="4.13.2"
if [ -f antlr-${VERSION}-complete.jar ]; then
  echo "ANTLR already present"
else
  curl -O https://www.antlr.org/download/antlr-${VERSION}-complete.jar
fi

antlr4="java -Xmx500M -jar antlr-${VERSION}-complete.jar"
$antlr4 -Dlanguage=Go -visitor -package expressions *.g4