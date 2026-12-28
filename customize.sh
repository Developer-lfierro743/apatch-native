SKIPMOUNT=true
PROPFILE=false
POSTFSDATA=false
LATESTARTSERVICE=true

ui_print "********************************"
ui_print " APatch Native 0.1.0-dev.14"
ui_print " Native Linux Container Runtime"
ui_print " Port Manager V2"
ui_print "********************************"

[ "$(uname -m)" = "aarch64" ] ||
    abort "ARM64 is currently required"

set_perm_recursive "$MODPATH" 0 0 0755 0644
set_perm_recursive "$MODPATH/bin" 0 0 0700 0700
set_perm_recursive "$MODPATH/config" 0 0 0700 0600
set_perm_recursive "$MODPATH/scripts" 0 0 0755 0700

set_perm "$MODPATH/service.sh" 0 0 0700
set_perm "$MODPATH/uninstall.sh" 0 0 0700
set_perm "$MODPATH/module.prop" 0 0 0644

for name in apn apn-netd apn-portd apn-portctl apn-cgroup; do
    [ -x "$MODPATH/bin/$name" ] ||
        abort "Missing executable: $name"
done

for name in bootstrap-host bootstrap-identity bootstrap-barrier; do
    [ -x "$MODPATH/scripts/$name.sh" ] ||
        abort "Missing bootstrap helper: $name"
done

[ -f "$MODPATH/config/resources.conf" ] ||
    abort "Missing resource configuration"

ui_print "Native runtime installed"
ui_print "Hybrid memory management installed"
ui_print "Hybrid cgroup helper installed"
ui_print "Automatic bootstrap delegation installed"
ui_print "Port Manager V2 installed"
ui_print "Existing Ubuntu installation preserved"
ui_print "Persistent configuration preserved"
ui_print "Reboot required to activate module installation"
