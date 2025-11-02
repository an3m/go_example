import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { toast } from 'react-toastify';
import { taskAPI } from '../services/api';

const Dashboard = () => {
  const [stats, setStats] = useState(null);
  const [overdueTasks, setOverdueTasks] = useState([]);
  const [tasksDueSoon, setTasksDueSoon] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadDashboardData();
  }, []);

  const loadDashboardData = async () => {
    try {
      const [statsResponse, overdueResponse, dueSoonResponse] = await Promise.all([
        taskAPI.getTaskStats(),
        taskAPI.getOverdueTasks(),
        taskAPI.getTasksDueSoon(),
      ]);

      setStats(statsResponse.data.stats);
      setOverdueTasks(overdueResponse.data.tasks);
      setTasksDueSoon(dueSoonResponse.data.tasks);
    } catch (error) {
      toast.error('Failed to load dashboard data');
      console.error('Dashboard error:', error);
    } finally {
      setLoading(false);
    }
  };

  const getPriorityColor = (priority) => {
    switch (priority) {
      case 'urgent': return 'badge-danger';
      case 'high': return 'badge-warning';
      case 'medium': return 'badge-primary';
      case 'low': return 'badge-secondary';
      default: return 'badge-secondary';
    }
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'completed': return 'badge-success';
      case 'in_progress': return 'badge-primary';
      case 'pending': return 'badge-warning';
      case 'cancelled': return 'badge-danger';
      default: return 'badge-secondary';
    }
  };

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleDateString();
  };

  if (loading) {
    return (
      <div className="container mt-4">
        <div className="loading">
          <div className="spinner"></div>
        </div>
      </div>
    );
  }

  return (
    <div className="container mt-4">
      <div className="d-flex justify-content-between align-items-center mb-4">
        <h1>Dashboard</h1>
        <Link to="/tasks/create" className="btn btn-primary">
          Create New Task
        </Link>
      </div>

      {/* Stats Cards */}
      <div className="row mb-4">
        <div className="col-md-3 mb-3">
          <div className="card text-center">
            <div className="card-body">
              <h3 className="text-primary">{stats?.total || 0}</h3>
              <p className="mb-0">Total Tasks</p>
            </div>
          </div>
        </div>
        <div className="col-md-3 mb-3">
          <div className="card text-center">
            <div className="card-body">
              <h3 className="text-warning">{stats?.pending || 0}</h3>
              <p className="mb-0">Pending</p>
            </div>
          </div>
        </div>
        <div className="col-md-3 mb-3">
          <div className="card text-center">
            <div className="card-body">
              <h3 className="text-primary">{stats?.in_progress || 0}</h3>
              <p className="mb-0">In Progress</p>
            </div>
          </div>
        </div>
        <div className="col-md-3 mb-3">
          <div className="card text-center">
            <div className="card-body">
              <h3 className="text-success">{stats?.completed || 0}</h3>
              <p className="mb-0">Completed</p>
            </div>
          </div>
        </div>
      </div>

      <div className="row">
        {/* Overdue Tasks */}
        <div className="col-md-6 mb-4">
          <div className="card">
            <div className="card-header">
              <h5 className="card-title">Overdue Tasks</h5>
            </div>
            <div className="card-body">
              {overdueTasks.length === 0 ? (
                <p className="text-muted">No overdue tasks</p>
              ) : (
                <div className="list-group">
                  {overdueTasks.map((task) => (
                    <div key={task.id} className="list-group-item">
                      <div className="d-flex justify-content-between align-items-start">
                        <div>
                          <h6 className="mb-1">{task.title}</h6>
                          <p className="mb-1 text-muted">{task.description}</p>
                          <small className="text-danger">
                            Due: {formatDate(task.due_date)}
                          </small>
                        </div>
                        <div>
                          <span className={`badge ${getPriorityColor(task.priority)}`}>
                            {task.priority}
                          </span>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>

        {/* Tasks Due Soon */}
        <div className="col-md-6 mb-4">
          <div className="card">
            <div className="card-header">
              <h5 className="card-title">Tasks Due Soon</h5>
            </div>
            <div className="card-body">
              {tasksDueSoon.length === 0 ? (
                <p className="text-muted">No tasks due soon</p>
              ) : (
                <div className="list-group">
                  {tasksDueSoon.map((task) => (
                    <div key={task.id} className="list-group-item">
                      <div className="d-flex justify-content-between align-items-start">
                        <div>
                          <h6 className="mb-1">{task.title}</h6>
                          <p className="mb-1 text-muted">{task.description}</p>
                          <small className="text-warning">
                            Due: {formatDate(task.due_date)}
                          </small>
                        </div>
                        <div>
                          <span className={`badge ${getPriorityColor(task.priority)}`}>
                            {task.priority}
                          </span>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Quick Actions */}
      <div className="row">
        <div className="col-12">
          <div className="card">
            <div className="card-header">
              <h5 className="card-title">Quick Actions</h5>
            </div>
            <div className="card-body">
              <div className="d-flex gap-3">
                <Link to="/tasks" className="btn btn-primary">
                  View All Tasks
                </Link>
                <Link to="/tasks/create" className="btn btn-success">
                  Create Task
                </Link>
                <Link to="/profile" className="btn btn-secondary">
                  Update Profile
                </Link>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Dashboard;




