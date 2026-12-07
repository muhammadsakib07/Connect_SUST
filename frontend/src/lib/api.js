const API_BASE_URL =
  import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1";

// Authentication token management
export const authStorage = {
  getToken() {
    return localStorage.getItem("connectsust_token");
  },

  saveToken(token) {
    localStorage.setItem("connectsust_token", token);
  },

  removeToken() {
    localStorage.removeItem("connectsust_token");
  },
};

// Central API request function
async function request(path, options = {}) {
  const { method = "GET", body, auth = false } = options;

  const headers = {
    "Content-Type": "application/json",
  };

  if (auth) {
    const token = authStorage.getToken();

    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    method,
    headers,
    ...(body !== undefined && {
      body: JSON.stringify(body),
    }),
  });

  const data = await response.json().catch(() => ({}));

  if (!response.ok) {
    throw new Error(
      data.error || data.message || `Request failed: ${response.status}`
    );
  }

  return data;
}

// All ConnectSUST API functions
export const api = {
  // Health
  health: () => request("/health"),

  // Authentication
  register: (userData) =>
    request("/auth/register", {
      method: "POST",
      body: userData,
    }),

  login: async (credentials) => {
    const data = await request("/auth/login", {
      method: "POST",
      body: credentials,
    });

    if (data.access_token) {
      authStorage.saveToken(data.access_token);
    }

    return data;
  },

  logout: () => authStorage.removeToken(),

  // Profile
  getMyProfile: () => request("/me/profile", { auth: true }),

  updateMyProfile: (profileData) =>
    request("/me/profile", {
      method: "PUT",
      body: profileData,
      auth: true,
    }),

  getPublicProfile: (username) =>
    request(`/users/${encodeURIComponent(username)}`),

  // Categories
  getCategories: () => request("/categories"),

  // Posts / Feed
  getFeed: (limit = 20, offset = 0) =>
    request(`/posts?limit=${limit}&offset=${offset}`),

  getPost: (id) => request(`/posts/${id}`),

  getMyPosts: (limit = 20, offset = 0) =>
    request(`/me/posts?limit=${limit}&offset=${offset}`, {
      auth: true,
    }),

  createPost: (postData) =>
    request("/posts", {
      method: "POST",
      body: postData,
      auth: true,
    }),

  updatePost: (id, postData) =>
    request(`/posts/${id}`, {
      method: "PUT",
      body: postData,
      auth: true,
    }),

  deletePost: (id) =>
    request(`/posts/${id}`, {
      method: "DELETE",
      auth: true,
    }),

  updatePostStatus: (id, status) =>
    request(`/posts/${id}/status`, {
      method: "PATCH",
      body: { status },
      auth: true,
    }),

  // Search and filtering
  searchPosts: (query, limit = 20, offset = 0) =>
    request(
      `/posts/search?q=${encodeURIComponent(query)}&limit=${limit}&offset=${offset}`
    ),

  filterPosts: (type) =>
    request(`/posts/filter?type=${encodeURIComponent(type)}`),

  getCategoryPosts: (categoryId, limit = 20, offset = 0) =>
    request(`/categories/${categoryId}/posts?limit=${limit}&offset=${offset}`),

  // Comments
  getComments: (postId) =>
    request(`/posts/${postId}/comments`),

  createComment: (postId, content) =>
    request(`/posts/${postId}/comments`, {
      method: "POST",
      body: { content },
      auth: true,
    }),

getLikes: (postId) =>
  request(`/posts/${postId}/likes`),

getMyLikeStatus: (postId) =>
  request(`/posts/${postId}/likes/me`, {
    auth: true,
  }),

likePost: (postId) =>
  request(`/posts/${postId}/likes`, {
    method: "POST",
    auth: true,
  }),

unlikePost: (postId) =>
  request(`/posts/${postId}/likes`, {
    method: "DELETE",
    auth: true,
  }),
  // Notifications
 getMyNotifications: () =>
    request("/notifications", {
      auth: true,
    }),
    getUnreadNotificationCount: () =>
    request("/notifications/unread-count", { auth: true }),

  markNotificationRead: (id) =>
    request(`/notifications/${id}/read`, {
      method: "PATCH",
      auth: true,
    }),
    markAllNotificationsRead: () =>
    request("/notifications/read-all", {
        method: "PATCH",
        auth: true,
    }),

 
};