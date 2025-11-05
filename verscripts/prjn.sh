#!/bin/bash
cat go.mod | head -n1|cut -d" " -f2
