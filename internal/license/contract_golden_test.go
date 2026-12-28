package license

// Golden values produced by Sign with the fixed 0x11 seed and fixed
// timestamps. They pin the Seatkey-compatible wire format: field names,
// field order, RFC3339 time encoding, and base64 envelope fields.
const (
	goldenTokenPayloadJSON = "{\"license_key\":\"SEAT-DEMO-0000-0001\",\"product\":\"uscreen\",\"customer_name\":\"Demo Kiosk\",\"device_id\":\"device-demo\",\"seats_max\":1,\"seats_used\":1,\"status\":\"active\",\"issued_at\":\"2026-01-01T00:00:00Z\",\"valid_until\":\"2027-01-01T00:00:00Z\",\"license_expires_at\":\"2028-01-01T00:00:00Z\",\"offline\":true}"
	goldenTokenPayload     = "eyJsaWNlbnNlX2tleSI6IlNFQVQtREVNTy0wMDAwLTAwMDEiLCJwcm9kdWN0IjoidXNjcmVlbiIsImN1c3RvbWVyX25hbWUiOiJEZW1vIEtpb3NrIiwiZGV2aWNlX2lkIjoiZGV2aWNlLWRlbW8iLCJzZWF0c19tYXgiOjEsInNlYXRzX3VzZWQiOjEsInN0YXR1cyI6ImFjdGl2ZSIsImlzc3VlZF9hdCI6IjIwMjYtMDEtMDFUMDA6MDA6MDBaIiwidmFsaWRfdW50aWwiOiIyMDI3LTAxLTAxVDAwOjAwOjAwWiIsImxpY2Vuc2VfZXhwaXJlc19hdCI6IjIwMjgtMDEtMDFUMDA6MDA6MDBaIiwib2ZmbGluZSI6dHJ1ZX0="
	goldenTokenSignature   = "XXqDgNGQXFLPrW6svKB6gzK8/Llqym0cDrKXjeYZbC9uTElh2V7tHwjrG78g0Vtssf/PMvsaBx13uGDen6OlCQ=="

	goldenRevPayloadJSON = "{\"type\":\"seatkey.revocation_list.v1\",\"generated_at\":\"2026-06-01T00:00:00Z\",\"entries\":[{\"license_key\":\"SEAT-DEMO-0000-0001\",\"device_id\":\"*\",\"revoked_at\":\"2026-05-01T00:00:00Z\",\"reason\":\"seat_freed\"}]}"
	goldenRevPayload     = "eyJ0eXBlIjoic2VhdGtleS5yZXZvY2F0aW9uX2xpc3QudjEiLCJnZW5lcmF0ZWRfYXQiOiIyMDI2LTA2LTAxVDAwOjAwOjAwWiIsImVudHJpZXMiOlt7ImxpY2Vuc2Vfa2V5IjoiU0VBVC1ERU1PLTAwMDAtMDAwMSIsImRldmljZV9pZCI6IioiLCJyZXZva2VkX2F0IjoiMjAyNi0wNS0wMVQwMDowMDowMFoiLCJyZWFzb24iOiJzZWF0X2ZyZWVkIn1dfQ=="
	goldenRevSignature   = "RipkUBnXvowUc8jE6nOCks2WwurcJvrqPjxlHyrODjX9oS1NTYRzaBS5rNQGLpU/oxf5RWSO7KVJAu6NqLitAw=="

	goldenPublicKey = "0EqyMnQrtKs6E2i9RhXk5tAiSrcaAWuvhSCjMsl3hzc="
)
