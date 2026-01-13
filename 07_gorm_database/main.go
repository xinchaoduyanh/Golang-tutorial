package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ============================================
// MODELS
// ============================================

// User model - GORM sẽ tạo table "users"
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:100;not null" json:"name"`
	Email     string         `gorm:"size:100;uniqueIndex;not null" json:"email"`
	Age       int            `gorm:"default:0" json:"age"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // Soft delete

	// Relationships
	Profile  Profile   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"profile,omitempty"`
	Posts    []Post    `gorm:"foreignKey:AuthorID" json:"posts,omitempty"`
	Comments []Comment `gorm:"foreignKey:UserID" json:"comments,omitempty"`
}

// Profile - HasOne relationship với User
type Profile struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	UserID    uint   `gorm:"uniqueIndex" json:"user_id"`
	Bio       string `gorm:"size:500" json:"bio"`
	Avatar    string `gorm:"size:255" json:"avatar"`
	Website   string `gorm:"size:255" json:"website"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Post - BelongsTo User (Author)
type Post struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:200;not null" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	Published bool      `gorm:"default:false" json:"published"`
	AuthorID  uint      `json:"author_id"`
	Author    User      `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Comments  []Comment `json:"comments,omitempty"`
	Tags      []Tag     `gorm:"many2many:post_tags;" json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Comment - BelongsTo User và Post
type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	UserID    uint      `json:"user_id"`
	User      User      `json:"user,omitempty"`
	PostID    uint      `json:"post_id"`
	Post      Post      `json:"post,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Tag - ManyToMany với Post
type Tag struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"size:50;uniqueIndex" json:"name"`
	Posts []Post `gorm:"many2many:post_tags;" json:"posts,omitempty"`
}

// ============================================
// MAIN
// ============================================

func main() {
	fmt.Println("=== GORM DATABASE TUTORIAL ===")
	fmt.Println()

	// Connect to SQLite (dễ cho demo, production dùng PostgreSQL/MySQL)
	db, err := gorm.Open(sqlite.Open("tutorial.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Log SQL queries
	})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	fmt.Println("✅ Connected to database")

	// Auto migrate - tạo/update tables
	err = db.AutoMigrate(&User{}, &Profile{}, &Post{}, &Comment{}, &Tag{})
	if err != nil {
		log.Fatal("Failed to migrate:", err)
	}
	fmt.Println("✅ Database migrated")
	fmt.Println()

	// Run examples
	createExamples(db)
	readExamples(db)
	updateExamples(db)
	deleteExamples(db)
	relationshipExamples(db)
	advancedQueries(db)
}

// ============================================
// CREATE
// ============================================

func createExamples(db *gorm.DB) {
	fmt.Println("📌 CREATE EXAMPLES")
	fmt.Println("----------------------------")

	// 1. Create single record
	user := User{
		Name:     "John Doe",
		Email:    "john@example.com",
		Age:      25,
		IsActive: true,
	}
	result := db.Create(&user)
	if result.Error != nil {
		log.Println("Error creating user:", result.Error)
	} else {
		fmt.Printf("Created user ID: %d, Rows affected: %d\n", user.ID, result.RowsAffected)
	}

	// 2. Create với selected fields
	db.Select("Name", "Email").Create(&User{
		Name:  "Jane Smith",
		Email: "jane@example.com",
		Age:   30, // sẽ bị bỏ qua
	})

	// 3. Batch create
	users := []User{
		{Name: "Alice", Email: "alice@example.com", Age: 28},
		{Name: "Bob", Email: "bob@example.com", Age: 35},
		{Name: "Charlie", Email: "charlie@example.com", Age: 22},
	}
	db.Create(&users)
	fmt.Printf("Batch created %d users\n", len(users))

	// 4. Create với associations
	userWithProfile := User{
		Name:  "David",
		Email: "david@example.com",
		Age:   40,
		Profile: Profile{
			Bio:     "Software Developer",
			Website: "https://david.dev",
		},
	}
	db.Create(&userWithProfile)
	fmt.Printf("Created user with profile, User ID: %d, Profile ID: %d\n",
		userWithProfile.ID, userWithProfile.Profile.ID)

	// 5. Create tags
	tags := []Tag{
		{Name: "golang"},
		{Name: "tutorial"},
		{Name: "database"},
	}
	db.Create(&tags)

	// 6. Create post với tags (ManyToMany)
	var author User
	db.First(&author) // Get first user

	var allTags []Tag
	db.Find(&allTags)

	post := Post{
		Title:    "Getting Started with GORM",
		Content:  "GORM is a great ORM for Go...",
		AuthorID: author.ID,
		Tags:     allTags[:2], // First 2 tags
	}
	db.Create(&post)
	fmt.Printf("Created post ID: %d with %d tags\n", post.ID, len(post.Tags))

	fmt.Println()
}

// ============================================
// READ
// ============================================

func readExamples(db *gorm.DB) {
	fmt.Println("📌 READ EXAMPLES")
	fmt.Println("----------------------------")

	// 1. Find by primary key
	var user User
	db.First(&user, 1) // Find by ID = 1
	fmt.Printf("First user: %s (%s)\n", user.Name, user.Email)

	// 2. Find by primary key với string
	db.First(&user, "id = ?", 2)
	fmt.Printf("User 2: %s\n", user.Name)

	// 3. Find all
	var users []User
	db.Find(&users)
	fmt.Printf("Total users: %d\n", len(users))

	// 4. Find với conditions
	var activeUsers []User
	db.Where("is_active = ?", true).Find(&activeUsers)
	fmt.Printf("Active users: %d\n", len(activeUsers))

	// 5. Find với multiple conditions
	var filteredUsers []User
	db.Where("age > ? AND is_active = ?", 25, true).Find(&filteredUsers)
	fmt.Printf("Users age > 25 and active: %d\n", len(filteredUsers))

	// 6. Find với struct (non-zero fields)
	db.Where(&User{IsActive: true}).Find(&filteredUsers)

	// 7. Find với map
	db.Where(map[string]interface{}{"is_active": true, "age": 25}).Find(&filteredUsers)

	// 8. Select specific columns
	var names []struct {
		Name  string
		Email string
	}
	db.Model(&User{}).Select("name", "email").Find(&names)
	fmt.Printf("Names: %v\n", names)

	// 9. Order, Limit, Offset
	var orderedUsers []User
	db.Order("created_at desc").Limit(5).Offset(0).Find(&orderedUsers)
	fmt.Printf("Latest 5 users: %d\n", len(orderedUsers))

	// 10. Count
	var count int64
	db.Model(&User{}).Where("age > ?", 20).Count(&count)
	fmt.Printf("Users age > 20: %d\n", count)

	// 11. First or Create
	var newUser User
	db.FirstOrCreate(&newUser, User{Email: "new@example.com"})
	fmt.Printf("FirstOrCreate: %s (ID: %d)\n", newUser.Email, newUser.ID)

	fmt.Println()
}

// ============================================
// UPDATE
// ============================================

func updateExamples(db *gorm.DB) {
	fmt.Println("📌 UPDATE EXAMPLES")
	fmt.Println("----------------------------")

	// 1. Save (update all fields)
	var user User
	db.First(&user, 1)
	user.Name = "John Updated"
	user.Age = 26
	db.Save(&user)
	fmt.Printf("Saved user: %s, Age: %d\n", user.Name, user.Age)

	// 2. Update single column
	db.Model(&User{}).Where("id = ?", 1).Update("age", 27)

	// 3. Update multiple columns với struct
	db.Model(&User{}).Where("id = ?", 1).Updates(User{
		Name: "John Doe Updated",
		Age:  28,
	})

	// 4. Update với map (có thể update zero values)
	db.Model(&User{}).Where("id = ?", 1).Updates(map[string]interface{}{
		"age":       0, // Sẽ update thành 0
		"is_active": false,
	})

	// 5. Update với Select (chỉ update selected fields)
	db.Model(&user).Select("Name").Updates(User{
		Name: "Only Name Updated",
		Age:  99, // Bị bỏ qua
	})

	// 6. Batch update
	db.Model(&User{}).Where("age < ?", 25).Update("is_active", true)

	fmt.Println("Updates completed")
	fmt.Println()
}

// ============================================
// DELETE
// ============================================

func deleteExamples(db *gorm.DB) {
	fmt.Println("📌 DELETE EXAMPLES")
	fmt.Println("----------------------------")

	// 1. Soft Delete (nếu model có DeletedAt field)
	var user User
	db.First(&user, 5) // Get user ID 5
	if user.ID != 0 {
		db.Delete(&user)
		fmt.Printf("Soft deleted user ID: %d\n", user.ID)
	}

	// 2. Delete với condition
	db.Where("email = ?", "new@example.com").Delete(&User{})

	// 3. Delete by primary key
	db.Delete(&User{}, 6)

	// 4. Batch delete
	db.Where("age < ?", 20).Delete(&User{})

	// 5. Find soft deleted records
	var deletedUsers []User
	db.Unscoped().Where("deleted_at IS NOT NULL").Find(&deletedUsers)
	fmt.Printf("Soft deleted users: %d\n", len(deletedUsers))

	// 6. Permanent delete (bỏ qua soft delete)
	// db.Unscoped().Delete(&user)

	fmt.Println()
}

// ============================================
// RELATIONSHIPS
// ============================================

func relationshipExamples(db *gorm.DB) {
	fmt.Println("📌 RELATIONSHIP EXAMPLES")
	fmt.Println("----------------------------")

	// 1. Preload HasOne
	var userWithProfile User
	db.Preload("Profile").First(&userWithProfile, 4) // David has profile
	fmt.Printf("User: %s, Bio: %s\n", userWithProfile.Name, userWithProfile.Profile.Bio)

	// 2. Preload HasMany
	var userWithPosts User
	db.Preload("Posts").First(&userWithPosts, 1)
	fmt.Printf("User: %s has %d posts\n", userWithPosts.Name, len(userWithPosts.Posts))

	// 3. Preload nested
	var postWithAuthor Post
	db.Preload("Author").Preload("Tags").First(&postWithAuthor, 1)
	fmt.Printf("Post: %s by %s, Tags: %d\n",
		postWithAuthor.Title, postWithAuthor.Author.Name, len(postWithAuthor.Tags))

	// 4. Preload with conditions
	var userWithPublishedPosts User
	db.Preload("Posts", "published = ?", true).First(&userWithPublishedPosts, 1)

	// 5. Preload all
	var fullUser User
	db.Preload("Profile").Preload("Posts.Tags").Preload("Comments").First(&fullUser, 1)

	// 6. Joins (more efficient than Preload for filtering)
	var usersWithPosts []User
	db.Joins("JOIN posts ON posts.author_id = users.id").
		Where("posts.published = ?", true).
		Find(&usersWithPosts)

	// 7. Association Mode - Add
	var user User
	db.First(&user, 1)

	var tag Tag
	db.First(&tag, 1)

	// Create a new post and associate
	newPost := Post{Title: "New Post", Content: "Content..."}
	db.Model(&user).Association("Posts").Append(&newPost)
	fmt.Printf("Added post to user, Total posts: %d\n",
		db.Model(&user).Association("Posts").Count())

	fmt.Println()
}

// ============================================
// ADVANCED QUERIES
// ============================================

func advancedQueries(db *gorm.DB) {
	fmt.Println("📌 ADVANCED QUERIES")
	fmt.Println("----------------------------")

	// 1. Raw SQL
	var users []User
	db.Raw("SELECT * FROM users WHERE age > ?", 20).Scan(&users)
	fmt.Printf("Raw SQL result: %d users\n", len(users))

	// 2. Exec (for UPDATE, DELETE, INSERT)
	db.Exec("UPDATE users SET age = age + 1 WHERE id = ?", 1)

	// 3. Group By
	type AgeGroup struct {
		Age   int
		Count int
	}
	var ageGroups []AgeGroup
	db.Model(&User{}).Select("age, count(*) as count").
		Group("age").Having("count > ?", 0).
		Find(&ageGroups)
	fmt.Printf("Age groups: %v\n", ageGroups)

	// 4. Subquery
	subQuery := db.Model(&User{}).Select("AVG(age)")
	var olderUsers []User
	db.Where("age > (?)", subQuery).Find(&olderUsers)
	fmt.Printf("Users older than average: %d\n", len(olderUsers))

	// 5. Transaction
	err := db.Transaction(func(tx *gorm.DB) error {
		// Create user
		user := User{Name: "Transaction User", Email: "tx@example.com"}
		if err := tx.Create(&user).Error; err != nil {
			return err // Rollback
		}

		// Create profile
		profile := Profile{UserID: user.ID, Bio: "Created in transaction"}
		if err := tx.Create(&profile).Error; err != nil {
			return err // Rollback
		}

		return nil // Commit
	})
	if err != nil {
		fmt.Println("Transaction failed:", err)
	} else {
		fmt.Println("Transaction committed successfully")
	}

	// 6. Scopes (reusable queries)
	var activeAdults []User
	db.Scopes(ActiveUsers, AgeGreaterThan(20)).Find(&activeAdults)
	fmt.Printf("Active adults: %d\n", len(activeAdults))

	// 7. Hooks example - định nghĩa trong model
	// BeforeCreate, AfterCreate, BeforeUpdate, AfterUpdate, etc.

	fmt.Println()
	fmt.Println("🎉 GORM TUTORIAL COMPLETED!")
}

// ============================================
// SCOPES (Reusable query conditions)
// ============================================

func ActiveUsers(db *gorm.DB) *gorm.DB {
	return db.Where("is_active = ?", true)
}

func AgeGreaterThan(age int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("age > ?", age)
	}
}

// ============================================
// HOOKS (Model callbacks)
// ============================================

// BeforeCreate hook - chạy trước khi insert
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// Validate hoặc modify data trước khi save
	if u.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	return nil
}

// AfterCreate hook - chạy sau khi insert
func (u *User) AfterCreate(tx *gorm.DB) error {
	// Log, send notification, etc.
	fmt.Printf("  [Hook] User created: %s\n", u.Name)
	return nil
}
