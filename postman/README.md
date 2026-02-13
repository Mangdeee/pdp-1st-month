# Task Manager API - Postman Collection

This directory contains a comprehensive Postman collection for testing and exploring the Go Task Manager API.

## 📁 Files Included

- `Task_Manager_API.postman_collection.json` - Complete API collection with all endpoints
- `Task_Manager_Development.postman_environment.json` - Development environment variables
- `Task_Manager_Production.postman_environment.json` - Production environment template

## 🚀 Quick Start

### 1. Import into Postman

1. Open Postman
2. Click **Import** button
3. Select all three JSON files from this directory
4. Click **Import**

### 2. Set Environment

1. In Postman, click the environment dropdown (top right)
2. Select **Task Manager - Development**
3. Ensure your Go application is running on `localhost:8080`

### 3. Start Testing

1. Begin with the **Health Check** request to verify connectivity
2. Use **Test Data Setup** folder to create sample tasks
3. Explore all CRUD operations in the **Tasks - CRUD Operations** folder

## 📋 Collection Structure

### 🏥 Health & Status

- **Health Check** - Verify API is running
- **Get Task Statistics** - View task counts and status breakdown

### 📝 Tasks - CRUD Operations

- **Create Task** - Add new tasks with validation
- **Get All Tasks** - List tasks with pagination
- **Get Specific Task** - Retrieve individual tasks
- **Update Task** - Modify existing tasks (partial updates supported)
- **Delete Task** - Remove tasks
- **Error Handling Examples** - Test validation and error responses

### 📄 Pagination & Filtering

- **Pagination Examples** - Test different page sizes and navigation
- **Default Values** - Verify default pagination behavior

### 🧪 Test Data Setup

- **Sample Task Creation** - Quickly populate the database with test data

## 🔧 Environment Variables

### Development Environment

- `base_url`: `http://localhost:8080`
- `api_version`: `v1`
- `task_id`: Dynamic variable set by test scripts

### Production Environment

- `base_url`: Your production API URL
- `api_key`: API authentication key (if implemented)

## ✅ Automated Tests

Each request includes automated tests that verify:

- ✅ Correct HTTP status codes
- ✅ Response structure validation
- ✅ Data integrity checks
- ✅ Error handling behavior

### Test Results Dashboard

After running requests, check the **Test Results** tab to see:

- Pass/fail status for each test
- Response times
- Assertion details

## 🎯 Usage Scenarios

### Scenario 1: Basic API Exploration

1. Run **Health Check**
2. Create a few tasks using **Create Task**
3. List tasks with **Get All Tasks**
4. Update task status with **Update Task**

### Scenario 2: Pagination Testing

1. Create multiple tasks using **Test Data Setup**
2. Test pagination with **Get Tasks - First Page**
3. Navigate to **Get Tasks - Second Page**
4. Verify **Default Pagination** behavior

### Scenario 3: Error Handling Validation

1. Try **Create Task - Validation Error** (empty title)
2. Test **Get Non-existent Task**
3. Attempt **Update Task - Invalid Status**
4. Try **Delete Non-existent Task**

### Scenario 4: Complete Workflow

1. Create → Read → Update → Delete cycle
2. Verify each step with appropriate tests
3. Check statistics after each operation

## 🛠️ Advanced Features

### Dynamic Variables

- `task_id` is automatically set when creating tasks
- Used in subsequent GET, PUT, DELETE requests
- No manual ID management required

### Pre-request Scripts

- Environment validation
- Dynamic data generation
- Request preprocessing

### Test Scripts

- Response validation
- Data extraction
- Environment variable updates
- Assertion reporting

## 🔍 API Endpoints Covered

| Method | Endpoint              | Description            |
| ------ | --------------------- | ---------------------- |
| GET    | `/health`             | Health check           |
| GET    | `/api/v1/tasks`       | List tasks (paginated) |
| POST   | `/api/v1/tasks`       | Create new task        |
| GET    | `/api/v1/tasks/:id`   | Get specific task      |
| PUT    | `/api/v1/tasks/:id`   | Update task            |
| DELETE | `/api/v1/tasks/:id`   | Delete task            |
| GET    | `/api/v1/tasks/stats` | Get task statistics    |

## 📊 Response Examples

### Successful Task Creation

```json
{
  "id": 1,
  "title": "Learn Go Fundamentals",
  "description": "Master goroutines, channels, and error handling",
  "status": "pending",
  "created_at": "2025-09-23T13:45:00Z",
  "updated_at": "2025-09-23T13:45:00Z"
}
```

### Paginated Task List

```json
{
    "data": [...],
    "total": 15,
    "page": 1,
    "page_size": 10,
    "total_pages": 2
}
```

### Error Response

```json
{
  "error": "validation_error",
  "message": "title is required"
}
```

## 🎨 Customization

### Adding New Requests

1. Right-click on appropriate folder
2. Select **Add Request**
3. Configure method, URL, headers, body
4. Add test scripts for validation

### Modifying Tests

1. Open request
2. Go to **Tests** tab
3. Modify JavaScript test code
4. Use Postman's built-in assertion library

### Environment Management

1. Create new environments for different stages
2. Update base URLs and authentication
3. Share environments with team members

## 🚨 Troubleshooting

### Connection Issues

- Verify Go application is running
- Check `base_url` in environment
- Ensure port 8080 is not blocked

### Test Failures

- Check API response format changes
- Verify environment variables are set
- Review console logs for detailed errors

### Authentication (Future)

- Update requests with auth headers
- Modify environment with API keys
- Implement OAuth flows if needed

## 📝 Notes

- Collection is designed for the current API version
- Tests assume PostgreSQL database is properly set up
- Some requests depend on others (create before update/delete)
- Error scenarios help validate API robustness

## 🤝 Contributing

When adding new endpoints to the API:

1. Add corresponding Postman requests
2. Include comprehensive test scripts
3. Update this documentation
4. Add example responses

---

**Happy Testing! 🚀**

This collection provides a complete testing environment for the Go Task Manager API, covering all functionality from basic CRUD operations to advanced error handling and pagination scenarios.
