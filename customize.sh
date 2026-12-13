SKIPMOUNT=true
PROPFILE=false
POSTFSDATA=false
LATESTARTSERVICE=true

ui_print "*******************************"
ui_print " APatch-Native 0.1.0-dev.2"
ui_print " Native Linux for Android"
ui_print "*******************************"

[ "$(uname -m)" = "aarch64" ] ||
    abort "ARM64 is currently required"

set_perm_recursive "$MODPATH" 0 0 0755 0644
set_perm "$MODPATH/service.sh" 0 0 0700
set_perm "$MODPATH/scripts/launch.sh" 0 0 0700
set_perm "$MODPATH/scripts/supervisor.sh" 0 0 0700
set_perm "$MODPATH/scripts/start-native.sh" 0 0 0700
set_perm "$MODPATH/scripts/start-native.sh" 0 0 0700
set_perm "$MODPATH/config/native.conf" 0 0 0600

ui_print "Native launcher installed"
ui_print "On-demand native Ubuntu startup enabled"
ui_print "Existing Ubuntu rootfs preserved"
