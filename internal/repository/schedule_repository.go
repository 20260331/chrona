package repository

// Schedule persistence is owned by task_repository.go because definition edits
// must atomically update task, schedule, retry policy, and task version.
