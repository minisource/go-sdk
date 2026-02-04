# Notifier API Client

Go client library for the Notifier microservice.

## Installation

```bash
go get github.com/minisource/go-sdk/notifier
```

## Usage

### Creating a Client

```go
import (
    "context"
    "time"
    
    "github.com/minisource/go-sdk/notifier"
)

func main() {
    client, err := notifier.NewClient(notifier.Config{
        Address: "localhost:9003",
        Timeout: 30 * time.Second,
    })
    if err != nil {
        panic(err)
    }
    defer client.Close()
    
    // Use the client...
}
```

### Sending Notifications

#### Send SMS

```go
notificationID, err := client.SendSMS(
    context.Background(),
    "user-123",
    "+1234567890",
    "Your verification code is 123456",
)
```

#### Send Email

```go
notificationID, err := client.SendEmail(
    context.Background(),
    "user-123",
    "user@example.com",
    "Welcome!",
    "Thanks for joining our service!",
)
```

#### Send with Custom Options

```go
notificationID, err := client.CreateNotification(context.Background(), &notifier.CreateNotificationRequest{
    UserID:         "user-123",
    Type:           notifier.NotificationType_NOTIFICATION_TYPE_EMAIL,
    Priority:       notifier.NotificationPriority_NOTIFICATION_PRIORITY_HIGH,
    RecipientEmail: "user@example.com",
    Subject:        "Important Update",
    Body:           "Your account needs attention",
    Metadata:       map[string]string{
        "category": "account",
        "severity": "high",
    },
})
```

### Batch Notifications

```go
ids, err := client.CreateBatchNotifications(context.Background(), []*notifier.CreateNotificationRequest{
    {
        UserID: "user-1",
        Type:   notifier.NotificationType_NOTIFICATION_TYPE_PUSH,
        Body:   "Message 1",
    },
    {
        UserID: "user-2",
        Type:   notifier.NotificationType_NOTIFICATION_TYPE_PUSH,
        Body:   "Message 2",
    },
})
```

### Retrieving Notifications

```go
notifications, total, err := client.GetUserNotifications(
    context.Background(),
    "user-123",
    1,  // page
    20, // pageSize
)

for _, notif := range notifications {
    fmt.Printf("%s: %s\n", notif.Type, notif.Body)
}
```

### Streaming Notifications

```go
err := client.StreamNotifications(
    context.Background(),
    "user-123",
    func(notification *notifier.Notification) error {
        fmt.Printf("Received: %s\n", notification.Body)
        return nil
    },
)
```

### Working with Templates

```go
// Create template
templateID, err := client.CreateTemplate(context.Background(), &notifier.CreateTemplateRequest{
    Name:    "welcome-email",
    Type:    notifier.NotificationType_NOTIFICATION_TYPE_EMAIL,
    Subject: "Welcome {{userName}}",
    Body:    "Hello {{userName}}, welcome!",
    Variables: []string{"userName"},
})

// Use template
notificationID, err := client.CreateNotification(context.Background(), &notifier.CreateNotificationRequest{
    UserID:     "user-123",
    Type:       notifier.NotificationType_NOTIFICATION_TYPE_EMAIL,
    TemplateID: templateID,
    Metadata:   map[string]string{
        "userName": "John Doe",
    },
})
```

### Managing Preferences

```go
// Get preferences
preferences, err := client.GetUserPreferences(context.Background(), "user-123")

// Update preference
err = client.UpdatePreference(context.Background(), &notifier.UpdatePreferenceRequest{
    UserId:          "user-123",
    Type:            notifier.NotificationType_NOTIFICATION_TYPE_EMAIL,
    IsEnabled:       true,
    AllowDigest:     true,
    DigestFrequency: "daily",
})
```

## Error Handling

```go
notificationID, err := client.SendSMS(ctx, userID, phone, body)
if err != nil {
    // Check for specific gRPC errors
    if status.Code(err) == codes.InvalidArgument {
        log.Printf("Invalid request: %v", err)
    } else if status.Code(err) == codes.Unavailable {
        log.Printf("Service unavailable: %v", err)
    } else {
        log.Printf("Unexpected error: %v", err)
    }
    return err
}
```

## License

MIT
