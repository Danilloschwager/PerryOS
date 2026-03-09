#!/bin/bash

echo "Applying PerryOS GNOME configuration..."

dconf load / < configs/gnome/settings.conf

echo "GNOME configuration applied."