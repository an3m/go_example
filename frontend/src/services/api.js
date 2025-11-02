import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api/v1';

// Create axios instance for authenticated requests
export const authAPI = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Create axios instance for public requests
export const publicAPI = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor to add auth token
authAPI.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor to handle auth errors
authAPI.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// Task API functions
export const taskAPI = {
  // Get all tasks
  getTasks: (params = {}) => authAPI.get('/tasks', { params }),
  
  // Get task by ID
  getTask: (id) => authAPI.get(`/tasks/${id}`),
  
  // Create new task
  createTask: (taskData) => authAPI.post('/tasks', taskData),
  
  // Update task
  updateTask: (id, taskData) => authAPI.put(`/tasks/${id}`, taskData),
  
  // Update task status
  updateTaskStatus: (id, status) => authAPI.patch(`/tasks/${id}/status`, { status }),
  
  // Delete task
  deleteTask: (id) => authAPI.delete(`/tasks/${id}`),
  
  // Get task statistics
  getTaskStats: () => authAPI.get('/tasks/stats'),
  
  // Get overdue tasks
  getOverdueTasks: () => authAPI.get('/tasks/overdue'),
  
  // Get tasks due soon
  getTasksDueSoon: () => authAPI.get('/tasks/due-soon'),
};

// User API functions
export const userAPI = {
  // Register user
  register: (userData) => publicAPI.post('/auth/register', userData),
  
  // Login user
  login: (credentials) => publicAPI.post('/auth/login', credentials),
  
  // Get user profile
  getProfile: () => authAPI.get('/users/profile'),
  
  // Update user profile
  updateProfile: (profileData) => authAPI.put('/users/profile', profileData),
  
  // Change password
  changePassword: (passwordData) => authAPI.put('/users/password', passwordData),
  
  // Deactivate account
  deactivateAccount: () => authAPI.delete('/users/account'),
};

// Health check
export const healthAPI = {
  check: () => publicAPI.get('/health'),
};




