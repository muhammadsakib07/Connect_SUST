# Project 250 — System Architecture

## 1. System Overview

Project 250 is a University Student Community Services Platform designed to help university students find, share, and manage useful community services.

The initial target users are students of Shahjalal University of Science and Technology (SUST), Sylhet, Bangladesh.

The application will provide a centralized platform for Lost & Found, Marketplace, To-Let, Service Directory, and student community interactions.

### Main Objectives

- Provide a centralized student community platform.
- Make it easier to find and share student-related services.
- Allow registered users to publish and manage listings.
- Provide secure authentication and role-based authorization.
- Allow administrators to moderate user-generated content.
- Build a maintainable application that can support future growth.

### Main Modules

1. Authentication and User Management
2. Home Feed
3. Lost & Found
4. Marketplace
5. To-Let
6. Service Directory
7. Comments and Inquiries
8. Admin Dashboard
9. Image Management

---

## 2. Technology Decisions

| Layer | Technology | Purpose |
|---|---|---|
| Frontend | React | User interface |
| Frontend tooling | Vite | Development and build |
| Styling | Tailwind CSS | Responsive design |
| Routing | React Router | Page navigation |
| Backend | Go | Business logic and APIs |
| API | REST + JSON | Frontend/backend communication |
| Database | PostgreSQL | Persistent data storage |
| Password security | bcrypt | Password hashing |
| Version control | Git and GitHub | Code management |
| API testing | Postman | API testing |
| Image storage | External object storage | Listing image storage |

### Architectural Approach

The application will follow a **Modular Monolithic Architecture**.

All backend modules will run within one Go application while maintaining separate responsibilities.

This approach is suitable for the initial MVP because it reduces deployment complexity and makes development easier.

Microservices are not required.

---

## 3. System Architecture

### High-Level Architecture

```mermaid
flowchart TD
    A[Student / Visitor / Admin]
    B[React Frontend]
    C[REST API]
    D[Go Backend]
    E[Authentication Middleware]
    F[Handlers]
    G[Services]
    H[Repositories]
    I[(PostgreSQL)]
    J[External Image Storage]

    A --> B
    B --> C
    C --> D
    D --> E
    E --> F
    F --> G
    G --> H
    H --> I
    G --> J
```

### Architecture Explanation

1. Users interact with the React frontend.
2. React sends HTTP requests to the Go backend.
3. The backend processes requests through API routes and middleware.
4. Handlers receive and validate incoming requests.
5. Services execute business rules.
6. Repositories communicate with PostgreSQL.
7. Images are stored in external storage.
8. The backend returns JSON responses to React.

---

## 4. Frontend Architecture

The frontend will be developed using React and Vite.

It will use reusable components and separate pages to keep the application organized.

### Main Responsibilities

- Display application pages.
- Handle user interactions.
- Manage forms and validation.
- Communicate with backend APIs.
- Manage authentication state.
- Display listings and comments.
- Provide responsive layouts.

### Proposed Frontend Structure

```text
frontend/
├── public/
├── src/
│   ├── assets/
│   ├── components/
│   │   ├── common/
│   │   ├── layout/
│   │   ├── listings/
│   │   └── forms/
│   ├── pages/
│   │   ├── Home/
│   │   ├── Auth/
│   │   ├── LostFound/
│   │   ├── Marketplace/
│   │   ├── ToLet/
│   │   ├── Services/
│   │   ├── Profile/
│   │   └── Admin/
│   ├── layouts/
│   ├── services/
│   │   └── api.js
│   ├── context/
│   ├── hooks/
│   ├── App.jsx
│   └── main.jsx
├── package.json
└── vite.config.js
```

### Frontend Responsibilities by Directory

- `components/`: Reusable UI elements.
- `pages/`: Application pages.
- `layouts/`: Shared page layouts.
- `services/`: API communication.
- `context/`: Shared application state.
- `hooks/`: Reusable React logic.
- `assets/`: Images, icons and other static resources.

### Routing

React Router will manage application navigation.

Example routes:

| Route | Purpose |
|---|---|
| `/` | Home feed |
| `/login` | Login |
| `/register` | Registration |
| `/lost-found` | Lost & Found |
| `/marketplace` | Marketplace |
| `/to-let` | Housing listings |
| `/services` | Service Directory |
| `/profile` | User profile |
| `/admin` | Admin dashboard |

Protected frontend routes improve navigation and user experience, but the backend must independently enforce authorization.

---

## 5. Backend Architecture

The backend will be developed using Go.

It will follow a modular monolithic structure with separate layers.

### Main Backend Layers

**1. Routes**

Define API endpoints and connect them to handlers.

**2. Middleware**

Process requests before they reach handlers.

Examples:

- Authentication middleware
- Authorization middleware
- CORS middleware
- Request logging
- Recovery from panics

**3. Handlers**

Receive HTTP requests, parse input, validate request formats and return HTTP responses.

**4. Services**

Contain application business logic.

Examples:

- User registration
- Login
- Listing creation
- Comment management
- Admin moderation

**5. Repositories**

Handle database operations.

Examples:

- Create user
- Find user by email
- Retrieve listings
- Update listing status
- Save comments

**6. Models**

Represent application data structures.

### Proposed Backend Structure

```text
backend/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── config/
│   ├── database/
│   ├── middleware/
│   ├── handlers/
│   ├── services/
│   ├── repositories/
│   ├── models/
│   └── routes/
│
├── migrations/
├── .env
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

The initial implementation will use this simple structure. Additional module-specific organization can be introduced when the codebase grows.

---

## 6. Database Architecture

PostgreSQL will be used as the primary relational database.

The database will store:

- User information
- Listing information
- Comments
- Service directory entries
- Categories
- Moderation information
- Image metadata and storage references

### Initial Database Entities

**Users**

| Field | Description |
|---|---|
| id | Unique user identifier |
| name | User's name |
| email | Unique email |
| password_hash | Hashed password |
| role | User or admin |
| is_verified | Verification status |
| created_at | Account creation time |

**Listings**

| Field | Description |
|---|---|
| id | Unique listing identifier |
| user_id | Listing owner |
| category_id | Listing category |
| title | Listing title |
| description | Listing details |
| location | Relevant location |
| status | Moderation/publication status |
| created_at | Creation time |

**Comments**

| Field | Description |
|---|---|
| id | Comment identifier |
| listing_id | Related listing |
| user_id | Comment author |
| content | Comment text |
| created_at | Creation time |

**Categories**

| Field | Description |
|---|---|
| id | Category identifier |
| name | Category name |
| description | Category description |

**Listing Images**

| Field | Description |
|---|---|
| id | Image identifier |
| listing_id | Related listing |
| image_url | External image URL |
| created_at | Upload time |

Additional fields and entities will be introduced when required by the actual features.

### Database Relationships

- One user can create multiple listings.
- One category can contain multiple listings.
- One listing can have multiple comments.
- One user can create multiple comments.
- One listing can have multiple images.

Foreign keys and appropriate indexes will maintain data integrity and improve query performance.

Database schema changes will be managed through migration files.

---

## 7. API Communication

The frontend and backend will communicate through REST APIs.

The API base path will be:

```text
/api/v1
```

### Example API Endpoints

**Authentication**

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/auth/register` | Register user |
| POST | `/auth/login` | Login |
| POST | `/auth/logout` | Logout |
| GET | `/auth/me` | Current user |

**Listings**

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/listings` | Retrieve listings |
| GET | `/listings/:id` | Retrieve one listing |
| POST | `/listings` | Create listing |
| PUT | `/listings/:id` | Update listing |
| DELETE | `/listings/:id` | Delete listing |

**Comments**

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/listings/:id/comments` | Retrieve comments |
| POST | `/listings/:id/comments` | Create comment |
| DELETE | `/comments/:id` | Delete comment |

**Admin**

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/admin/listings` | View moderation queue |
| PATCH | `/admin/listings/:id/status` | Moderate listing |
| DELETE | `/admin/listings/:id` | Remove listing |

The endpoint list will be refined as modules are implemented.

### Standard JSON Response

Successful response:

```json
{
  "success": true,
  "message": "Listing created successfully",
  "data": {}
}
```

Error response:

```json
{
  "success": false,
  "message": "Invalid request",
  "errors": {}
}
```

---

## 8. Authentication and Authorization

Authentication will be implemented in the Go backend.

### Registration Flow

1. User submits registration information.
2. Backend validates the information.
3. Password is hashed using bcrypt.
4. User information is saved in PostgreSQL.
5. Backend returns the appropriate response.

### Login Flow

1. User submits email and password.
2. Backend finds the account.
3. Backend verifies the password hash.
4. Backend creates an authenticated session.
5. User receives the authentication credentials.

JWT-based authentication will be used.

For improved security, access tokens should be short-lived. Refresh tokens, if implemented, should be securely stored and revocable. Prefer HttpOnly, Secure and appropriate SameSite cookies for browser-based refresh sessions.

### Authorization

Two roles will be supported initially:

- `user`
- `admin`

Normal users can manage their own listings and comments.

Administrators can moderate listings and manage relevant platform content.

The backend will enforce permissions on every protected operation. Frontend route protection alone is not sufficient.

### Admin Account

The initial admin account will be configured manually through a secure setup process or environment configuration.

Public registration must never allow a user to assign themselves the admin role.

---

## 9. Error Handling Strategy

The backend will use consistent HTTP status codes and JSON error responses.

| Status | Meaning |
|---|---|
| 200 | Successful request |
| 201 | Resource created |
| 400 | Invalid request |
| 401 | Authentication required |
| 403 | Permission denied |
| 404 | Resource not found |
| 409 | Conflict |
| 422 | Validation failure |
| 500 | Internal server error |

### Error Handling Principles

- Validate user input.
- Avoid exposing internal errors to users.
- Log useful diagnostic information.
- Handle database failures.
- Use consistent response formats.
- Display understandable error messages in React.

---

## 10. Security Considerations

Security is important because the platform will handle real student information.

### Authentication Security

- Hash passwords using bcrypt.
- Never store plain-text passwords.
- Use secure token handling.
- Protect private API endpoints.
- Prevent unauthorized role assignment.

### Database Security

- Use parameterized SQL queries.
- Never expose database credentials.
- Use environment variables.
- Restrict database permissions.

### API Security

- Validate incoming data.
- Configure CORS carefully.
- Apply authentication and authorization.
- Limit request sizes.
- Protect against SQL injection.
- Add rate limiting to sensitive endpoints.

### File Upload Security

- Restrict accepted file types.
- Limit file sizes.
- Validate uploaded content.
- Store files externally.
- Avoid trusting user-provided filenames.

### General Security

- Keep secrets out of Git.
- Use HTTPS in production.
- Avoid exposing sensitive user information.
- Log administrative actions where appropriate.
- Implement ownership checks for user-managed resources.

---

## 11. Image Management

Images will be stored using an external image or object storage service.

The database will store image URLs and related metadata rather than storing large image files directly.

### Upload Flow

1. User selects an image.
2. React submits the image to the Go backend.
3. Backend validates the file.
4. Backend uploads the image to external storage.
5. Backend saves the resulting URL in PostgreSQL.
6. React displays the uploaded image.

The specific storage provider will be selected during implementation.

---

## 12. Development Workflow

Development will follow small, manageable milestones.

### Phase 1: Project Initialization

- Create project directory.
- Initialize React with Vite.
- Initialize Go backend.
- Configure PostgreSQL.
- Set up Git.
- Configure environment variables.

### Phase 2: Backend Foundation

- Configure database connection.
- Create database migrations.
- Establish API routes.
- Implement common error handling.
- Test initial endpoints.

### Phase 3: Authentication

- Registration.
- Login.
- Logout.
- Authentication middleware.
- Role-based authorization.

### Phase 4: Frontend Foundation

- Configure React Router.
- Create layouts.
- Build reusable components.
- Connect frontend to backend.
- Implement authentication pages.

### Phase 5: Main Features

- Home feed.
- Lost & Found.
- Marketplace.
- To-Let.
- Service Directory.
- Comments and inquiries.

### Phase 6: Administration

- Admin authentication and permissions.
- Moderation queue.
- Listing approval and rejection.
- Content management.

### Phase 7: Testing and Deployment

- API testing.
- Frontend testing.
- Security checks.
- Responsive design.
- Production configuration.
- Deployment.

### AI-Assisted Development

AI tools will assist with code generation, debugging, documentation and testing.

Every generated feature should be:

1. Reviewed before acceptance.
2. Integrated into the existing architecture.
3. Tested independently.
4. Checked for security issues.
5. Committed to Git after successful verification.

---

## 13. Future Improvements

The architecture should allow future features without making the initial MVP unnecessarily complex.

Possible improvements:

- Student verification system.
- Notifications.
- Advanced search and filtering.
- Better moderation tools.
- Analytics dashboard.
- Additional universities.
- Improved user profiles.

These features are not required for the initial MVP.

---

## 14. Conclusion

Project 250 will use a modular monolithic architecture with React, Go and PostgreSQL.

The architecture prioritizes:

- Simplicity
- Security
- Maintainability
- Clear separation of responsibilities
- Fast MVP development
- Future extensibility

The development will proceed incrementally, with each feature implemented, tested and integrated before moving to the next milestone.

**Next milestone: Project Initialization & Environment Setup.**