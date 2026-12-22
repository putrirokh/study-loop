package filebased

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/putrirokh/study-loop/db"
	"github.com/putrirokh/study-loop/model"

	"go.etcd.io/bbolt"
)

// ErrRecordNotFound is an alias of the shared storage sentinel so the
// file driver and its callers keep working unchanged.
var ErrRecordNotFound = db.ErrRecordNotFound

// Data implements db.Storage on top of a bbolt key-value file.
var _ db.Storage = (*Data)(nil)

// nextStringID returns the highest decimal-string key in the bucket plus
// one, for auto-assigning IDs on insert. Tasks and categories are keyed
// by decimal string; users use itob keys and manage their own IDs.
func nextStringID(b *bbolt.Bucket) (int, error) {
	maxID := 0
	err := b.ForEach(func(k, _ []byte) error {
		if k == nil {
			return nil
		}
		if id, err := strconv.Atoi(string(k)); err == nil && id > maxID {
			maxID = id
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return maxID + 1, nil
}

type Data struct {
	DB *bbolt.DB
}

// InitDB opens (creating if needed) the database at the default path.
func InitDB() (*Data, error) {
	return InitDBPath("file.db")
}

// InitDBPath opens (creating if needed) the bbolt database at path.
func InitDBPath(path string) (*Data, error) {
	db, err := bbolt.Open(path, 0600, &bbolt.Options{Timeout: 2 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("error opening database: %v", err)
	}

	err = db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("Tasks"))
		if err != nil {
			return fmt.Errorf("create tasks bucket: %v", err)
		}
		_, err = tx.CreateBucketIfNotExists([]byte("Categories"))
		if err != nil {
			return fmt.Errorf("create categories bucket: %v", err)
		}
		_, err = tx.CreateBucketIfNotExists([]byte("Users"))
		if err != nil {
			return fmt.Errorf("create users bucket: %v", err)
		}
		_, err = tx.CreateBucketIfNotExists([]byte("Blocks"))
		if err != nil {
			return fmt.Errorf("create blocks bucket: %v", err)
		}
		_, err = tx.CreateBucketIfNotExists([]byte("Activity"))
		if err != nil {
			return fmt.Errorf("create activity bucket: %v", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &Data{DB: db}, nil
}

func (data *Data) StoreTask(task model.Task) error {
	return data.DB.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Tasks"))
		if task.ID <= 0 {
			// Insert without an explicit ID: auto-assign so concurrent
			// adds cannot collide on key "0".
			id, err := nextStringID(b)
			if err != nil {
				return err
			}
			task.ID = id
		}
		taskJSON, err := json.Marshal(task)
		if err != nil {
			return err
		}
		return b.Put([]byte(fmt.Sprintf("%d", task.ID)), taskJSON)
	})
}

func (data *Data) StoreCategory(category model.Category) error {
	return data.DB.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Categories"))
		if category.ID <= 0 {
			id, err := nextStringID(b)
			if err != nil {
				return err
			}
			category.ID = id
		}
		categoryJSON, err := json.Marshal(category)
		if err != nil {
			return err
		}
		return b.Put([]byte(fmt.Sprintf("%d", category.ID)), categoryJSON)
	})
}

func (data *Data) UpdateTask(id int, task model.Task) error {
	return data.StoreTask(task) // Reuse StoreTask as it will replace the existing entry
}

func (data *Data) UpdateCategory(id int, category model.Category) error {
	return data.StoreCategory(category) // Reuse StoreCategory as it will replace the existing entry
}

func (data *Data) DeleteTask(id int) error {
	return data.DB.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Tasks"))
		return b.Delete([]byte(fmt.Sprintf("%d", id)))
	})
}

func (data *Data) DeleteCategory(id int) error {
	return data.DB.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Categories"))
		return b.Delete([]byte(fmt.Sprintf("%d", id)))
	})
}

func (data *Data) GetTaskByID(id int) (*model.Task, error) {
	var task model.Task
	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Tasks"))
		v := b.Get([]byte(fmt.Sprintf("%d", id)))
		if v == nil {
			return ErrRecordNotFound
		}
		return json.Unmarshal(v, &task)
	})
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (data *Data) GetCategoryByID(id int) (*model.Category, error) {
	var category model.Category
	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Categories"))
		v := b.Get([]byte(fmt.Sprintf("%d", id)))
		if v == nil {
			return ErrRecordNotFound
		}
		return json.Unmarshal(v, &category)
	})
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (data *Data) GetTasks(userID int) ([]model.Task, error) {
	var tasks []model.Task
	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Tasks"))
		return b.ForEach(func(k, v []byte) error {
			var task model.Task
			if err := json.Unmarshal(v, &task); err != nil {
				log.Println("Error unmarshaling task:", err)
				return nil // Continue despite error
			}
			if task.UserID != userID {
				return nil // only the requested user's tasks (ADR-0003)
			}
			tasks = append(tasks, task)
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("error fetching tasks: %v", err)
	}
	return tasks, nil
}

func (data *Data) GetCategories() ([]model.Category, error) {
	var categories []model.Category
	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Categories"))
		return b.ForEach(func(k, v []byte) error {
			var category model.Category
			if err := json.Unmarshal(v, &category); err != nil {
				log.Println("Error unmarshaling category:", err)
				return nil // Continue despite error
			}
			categories = append(categories, category)
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("error fetching categories: %v", err)
	}
	return categories, nil
}

// ReplaceStudyBlocks deletes the user's previous schedule and stores
// the new one in a single write transaction.
func (data *Data) ReplaceStudyBlocks(userID int, blocks []model.StudyBlock) error {
	return data.DB.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Blocks"))
		if b == nil {
			return fmt.Errorf("blocks bucket not found")
		}

		// Collect keys first: deletion while iterating is not allowed.
		var toDelete [][]byte
		err := b.ForEach(func(k, v []byte) error {
			var blk model.StudyBlock
			if err := json.Unmarshal(v, &blk); err != nil {
				return nil // skip bad records
			}
			if blk.UserID == userID {
				toDelete = append(toDelete, append([]byte{}, k...))
			}
			return nil
		})
		if err != nil {
			return err
		}
		for _, k := range toDelete {
			if err := b.Delete(k); err != nil {
				return err
			}
		}

		// Sequence keys keep insertion (day) order.
		maxID := 0
		err = b.ForEach(func(k, _ []byte) error {
			if id := btoi(k); id > maxID {
				maxID = id
			}
			return nil
		})
		if err != nil {
			return err
		}

		for i := range blocks {
			maxID++
			blocks[i].ID = maxID
			blocks[i].UserID = userID
			v, err := json.Marshal(blocks[i])
			if err != nil {
				return err
			}
			if err := b.Put(itob(maxID), v); err != nil {
				return err
			}
		}
		return nil
	})
}

func (data *Data) GetStudyBlocks(userID int) ([]model.StudyBlock, error) {
	var blocks []model.StudyBlock
	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Blocks"))
		if b == nil {
			return fmt.Errorf("blocks bucket not found")
		}
		return b.ForEach(func(_, v []byte) error {
			var blk model.StudyBlock
			if err := json.Unmarshal(v, &blk); err != nil {
				return nil // skip bad records
			}
			if blk.UserID == userID {
				blocks = append(blocks, blk)
			}
			return nil
		})
	})
	return blocks, err
}

// AppendActivity stores one audit entry under a new sequence key.
func (data *Data) AppendActivity(entry model.ActivityLog) error {
	return data.DB.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Activity"))
		if b == nil {
			return fmt.Errorf("activity bucket not found")
		}
		maxID := int64(0)
		err := b.ForEach(func(k, _ []byte) error {
			if id := int64(btoi(k)); id > maxID {
				maxID = id
			}
			return nil
		})
		if err != nil {
			return err
		}
		maxID++
		entry.ID = maxID
		if entry.CreatedAt.IsZero() {
			entry.CreatedAt = time.Now()
		}
		v, err := json.Marshal(entry)
		if err != nil {
			return err
		}
		return b.Put(itob(int(maxID)), v)
	})
}

// GetActivity returns the user's most recent entries, newest first.
func (data *Data) GetActivity(userID int, limit int) ([]model.ActivityLog, error) {
	if limit <= 0 {
		limit = 50
	}
	var out []model.ActivityLog
	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Activity"))
		if b == nil {
			return fmt.Errorf("activity bucket not found")
		}
		c := b.Cursor()
		for k, v := c.Last(); k != nil && len(out) < limit; k, v = c.Prev() {
			var e model.ActivityLog
			if err := json.Unmarshal(v, &e); err != nil {
				continue // skip bad records
			}
			if e.UserID == userID {
				out = append(out, e)
			}
		}
		return nil
	})
	return out, err
}

func (data *Data) Reset() error {
	return data.DB.Update(func(tx *bbolt.Tx) error {
		if err := tx.DeleteBucket([]byte("Tasks")); err != nil {
			return err
		}
		if err := tx.DeleteBucket([]byte("Categories")); err != nil {
			return err
		}
		if err := tx.DeleteBucket([]byte("Users")); err != nil {
			return err
		}

		return nil
	})
}

func (data *Data) CloseDB() error {
	return data.DB.Close()
}

func (data *Data) GetTaskListByCategory(categoryID int, userID int) ([]model.TaskCategory, error) {
	var taskCategories []model.TaskCategory
	category, err := data.GetCategoryByID(categoryID)
	if err != nil {
		return nil, fmt.Errorf("error fetching category: %v", err)
	}

	err = data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Tasks"))
		if b == nil {
			return fmt.Errorf("tasks bucket not found")
		}
		return b.ForEach(func(k, v []byte) error {
			var task model.Task
			if err := json.Unmarshal(v, &task); err != nil {
				log.Printf("Error unmarshaling task: %v", err)
				return nil // Continue processing next item in case of error
			}
			if task.CategoryID == categoryID && task.UserID == userID {
				taskCategories = append(taskCategories, model.TaskCategory{
					ID:       task.ID,
					Title:    task.Title,
					Category: category.Name,
				})
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("error fetching tasks for category %d: %v", categoryID, err)
	}
	if len(taskCategories) == 0 {
		return nil, fmt.Errorf("no tasks found for category ID: %d", categoryID)
	}
	return taskCategories, nil
}

func (data *Data) GetUserByEmail(email string) (model.User, error) {
	var user model.User
	found := false // Flag to check if the user is found

	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Users"))
		if b == nil {
			return fmt.Errorf("users bucket not found")
		}

		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var u model.User
			if err := json.Unmarshal(v, &u); err != nil {
				continue // Skip on unmarshal error
			}
			if u.Email == email {
				user = u
				found = true
				break // Stop the loop once the user is found
			}
		}
		return nil // Return nil error from the View transaction
	})

	if err != nil {
		return model.User{}, err // Return the error if the transaction failed
	}
	if !found {
		return model.User{}, nil // Return an empty User struct and nil error if not found
	}
	return user, nil // Return the found user and nil error
}

func (data *Data) GetUserByID(id int) (model.User, error) {
	var user model.User
	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Users"))
		if b == nil {
			return fmt.Errorf("users bucket not found")
		}
		v := b.Get(itob(id))
		if v == nil {
			return ErrRecordNotFound
		}
		return json.Unmarshal(v, &user)
	})
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (data *Data) GetUsers() ([]model.User, error) {
	var users []model.User
	err := data.DB.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("Users"))
		if b == nil {
			return fmt.Errorf("users bucket not found")
		}
		return b.ForEach(func(_, v []byte) error {
			var u model.User
			if err := json.Unmarshal(v, &u); err != nil {
				return nil // skip bad records
			}
			users = append(users, u)
			return nil
		})
	})
	return users, err
}

func (data *Data) CreateUser(user model.User) (model.User, error) {
	err := data.DB.Update(func(tx *bbolt.Tx) error {
		usersBucket := tx.Bucket([]byte("Users"))
		if usersBucket == nil {
			return fmt.Errorf("users bucket not found")
		}

		// Find the highest existing ID
		maxID := 0
		err := usersBucket.ForEach(func(k, v []byte) error {
			id := btoi(k)
			if id > maxID {
				maxID = id
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("error reading user IDs: %v", err)
		}

		// Set the new user's ID to maxID + 1
		newUserID := maxID + 1
		user.ID = newUserID // Assuming User.ID is of type int

		userJSON, err := json.Marshal(user)
		if err != nil {
			return fmt.Errorf("error marshaling user: %v", err)
		}

		// Store the new user with the new ID
		return usersBucket.Put(itob(newUserID), userJSON)
	})
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

// itob converts an integer to a byte slice
func itob(v int) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(v))
	return b
}

// btoi converts a byte slice to an integer
func btoi(b []byte) int {
	if len(b) < 8 {
		return 0
	}
	return int(binary.BigEndian.Uint64(b))
}

func (data *Data) GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error) {
	var results []model.UserTaskCategory

	err := data.DB.View(func(tx *bbolt.Tx) error {
		usersBucket := tx.Bucket([]byte("Users"))
		tasksBucket := tx.Bucket([]byte("Tasks"))
		categoriesBucket := tx.Bucket([]byte("Categories"))

		if usersBucket == nil || tasksBucket == nil || categoriesBucket == nil {
			return fmt.Errorf("one or more required buckets do not exist")
		}

		return usersBucket.ForEach(func(_, userValue []byte) error {
			var user model.User
			if err := json.Unmarshal(userValue, &user); err != nil {
				return err // skip badly formatted user records
			}

			if user.ID != userID {
				// Only the requested user's rows are returned (see ADR-0003).
				return nil
			}

			// Now fetch tasks for the user
			return tasksBucket.ForEach(func(_, taskValue []byte) error {
				var task model.Task
				if err := json.Unmarshal(taskValue, &task); err != nil {
					return err // skip badly formatted task records
				}

				if task.UserID == user.ID { // Check if the task belongs to the user
					var category model.Category
					catValue := categoriesBucket.Get([]byte(fmt.Sprintf("%d", task.CategoryID)))
					if catValue != nil {
						if err := json.Unmarshal(catValue, &category); err != nil {
							return err // skip badly formatted category records
						}
					}

					result := model.UserTaskCategory{
						ID:       int(user.ID),
						Fullname: user.Fullname,
						Email:    user.Email,
						Task:     task.Title,
						Deadline: task.Deadline,
						Priority: task.Priority,
						Status:   task.Status,
						Category: category.Name,
					}
					results = append(results, result)

				}
				return nil
			})
		})
	})

	if err != nil {
		return nil, err
	}
	return results, nil
}
