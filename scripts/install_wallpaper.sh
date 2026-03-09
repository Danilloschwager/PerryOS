#!/bin/bash

echo "Installing PerryOS wallpaper..."

sudo mkdir -p /usr/share/backgrounds/perryos

sudo cp "configs/gnome/wallpaper/ChatGPT Image 9 de mar. de 2026, 14_28_54.png" \
"/usr/share/backgrounds/perryos/perryos-wallpaper.png"

echo "Wallpaper installed."