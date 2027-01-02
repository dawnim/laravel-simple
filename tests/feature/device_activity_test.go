package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
)

const activityURL = "/api/device-activity"

func TestDeviceActivity(t *testing.T) {
	c, admin := communityAdmin(t)
	key := "e44e0bde-8eb4-4d0a-b145-bced852c9b20"
	f := map[string]string{"device_key": key, "platform": "android", "app_version": "1.1.3", "resource_version": "1.1.3", "channel": "official"}
	c.PostJSON(activityURL, f).AssertOK()
	c.PostJSON(activityURL, f).AssertOK()
	c.AssertDatabaseCount("admin_devices", 1).AssertDatabaseCount("admin_device_days", 1).AssertDatabaseCount("admin_device_users", 0)
	_, uid := forumUser(c, "alice")
	first := mobileLogin(c, "alice", "android")
	first.PostJSON(activityURL, f).AssertOK()
	f["error_code"] = "location_timeout"
	first.PostJSON(activityURL, f).AssertOK()
	first.PostJSON(activityURL, f).AssertOK()
	c.AssertDatabaseHas("admin_client_errors", db.Values{"error_code": "location_timeout", "occurrences": 2})
	c.AssertDatabaseHas("admin_device_users", db.Values{"user_id": uid, "login_count": 1})
	first.GetJSON("/admin/devices").AssertStatus(401)
	list := admin.GetJSON("/admin/devices?unique_id=" + publicUID(c, uid)).AssertOK()
	list.AssertJSONPath("data.total", 1).AssertDontSee(key)
	admin.GetJSON("/admin/devices/1").AssertOK().AssertDontSee(key).AssertJSONPath("data.users.0.active", true).AssertJSONMissingPath("data.users.0.user_id")
	admin.GetJSON("/admin/devices/1/identifier").AssertOK().AssertJSONPath("data.device_key", key)
	first.PostJSON("/api/logout", nil).AssertStatus(204)
	admin.GetJSON("/admin/devices/1").AssertOK().AssertJSONPath("data.users.0.active", false)
	c.Travel(24 * time.Hour)
	admin = loginTestAdmin(c)
	f["error_code"], f["error_version"] = "update_rollback", "1.1.4"
	relogin := mobileLogin(c, "alice", "android")
	relogin.PostJSON(activityURL, f).AssertOK()
	c.AssertDatabaseCount("admin_device_users", 1).AssertDatabaseHas("admin_device_users", db.Values{"user_id": uid, "login_count": 2})
	c.AssertDatabaseCount("admin_client_errors", 2).AssertDatabaseHas("admin_client_errors", db.Values{"resource_version": "1.1.4", "error_code": "update_rollback"})
	c.AssertDatabaseHas("admin_devices", db.Values{"resource_version": "1.1.3"})
	delete(f, "error_version")
	delete(f, "error_code")
	f["app_version"] = "1.1.5"
	f["channel"] = "store"
	_, otherID := forumUser(c, "buddy")
	mobileLogin(c, "buddy", "android").PostJSON(activityURL, f).AssertOK()
	c.AssertDatabaseCount("admin_devices", 1).AssertDatabaseCount("admin_device_days", 2)
	c.AssertDatabaseHas("admin_devices", db.Values{"device_key": key, "first_version": "1.1.3", "app_version": "1.1.5", "channel": "official"})
	c.AssertDatabaseCount("admin_device_users", 2).AssertDatabaseHas("admin_device_users", db.Values{"user_id": otherID})
	admin.GetJSON("/admin/devices/retention?days=2").AssertOK().AssertJSONPath("data.items.1.day1", 1)
	f["platform"] = "ios"
	mobileLogin(c, "alice", "ios").PostJSON(activityURL, f).AssertOK()
	c.AssertDatabaseCount("admin_devices", 2).AssertDatabaseCount("admin_device_users", 3)
	admin.GetJSON("/admin/devices?unique_id="+publicUID(c, uid)).AssertOK().AssertJSONPath("data.total", 2)
}

func TestDeviceActivityInput(t *testing.T) {
	c, _ := communityAdmin(t)
	key := "a236ccb5-0758-4208-b9aa-d2fbb20ca414"
	c.PostJSON(activityURL, map[string]string{"device_key": "not-a-uuid", "platform": "ios"}).AssertStatus(422)
	c.PostJSON(activityURL, map[string]string{"device_key": key, "platform": "unknown"}).AssertStatus(422)
	c.PostJSON(activityURL, map[string]string{"device_key": key, "platform": "pwa", "error_code": "raw exception text"}).AssertStatus(422)
	c.AssertDatabaseCount("admin_devices", 0)
	now := c.Now()
	c.TravelTo(time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location()))
	web, _ := forumUser(c, "linye")
	for _, platform := range []string{"web", "pwa", "weapp"} {
		web.PostJSON(activityURL, map[string]string{"platform": platform, "device_key": key}).AssertOK().AssertJSONPath("day_remaining", 1)
	}
	c.AssertDatabaseCount("admin_devices", 3).AssertDatabaseCount("admin_device_users", 1)
}
