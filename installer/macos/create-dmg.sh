#!/bin/bash
# 天璇AutoAgent编程系统 — macOS DMG 创建脚本
# 使用方法: bash installer/macos/create-dmg.sh

set -e

APP_NAME="天璇AutoAgent"
APP_PATH="build/bin/${APP_NAME}.app"
DMG_NAME="${APP_NAME}-1.0.0.dmg"

if [ ! -d "$APP_PATH" ]; then
    echo "Error: ${APP_PATH} not found. Run 'make build-mac' first."
    exit 1
fi

echo "Creating DMG: ${DMG_NAME}..."

# Use create-dmg if available, otherwise use hdiutil
if command -v create-dmg &> /dev/null; then
    create-dmg \
        --volname "${APP_NAME} 安装" \
        --volicon "build/appicon.icns" \
        --window-pos 200 120 \
        --window-size 600 400 \
        --icon-size 100 \
        --icon "${APP_NAME}.app" 175 190 \
        --app-drop-link 425 190 \
        "${DMG_NAME}" \
        "${APP_PATH}"
else
    echo "create-dmg not found, using hdiutil..."
    DMG_TEMP=$(mktemp -d)
    cp -R "${APP_PATH}" "${DMG_TEMP}/"
    ln -s /Applications "${DMG_TEMP}/Applications"
    hdiutil create -volname "${APP_NAME}" \
        -srcfolder "${DMG_TEMP}" \
        -ov -format UDZO \
        "${DMG_NAME}"
    rm -rf "${DMG_TEMP}"
fi

echo "DMG created: ${DMG_NAME}"
