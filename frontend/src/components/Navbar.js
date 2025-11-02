import React from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';

const Navbar = () => {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  return (
    <nav style={{ 
      backgroundColor: '#007bff', 
      color: 'white', 
      padding: '1rem 0',
      boxShadow: '0 2px 4px rgba(0,0,0,0.1)'
    }}>
      <div className="container">
        <div className="d-flex justify-content-between align-items-center">
          <div>
            <Link 
              to="/dashboard" 
              style={{ 
                color: 'white', 
                textDecoration: 'none', 
                fontSize: '1.5rem', 
                fontWeight: 'bold' 
              }}
            >
              Task Manager
            </Link>
          </div>
          
          {user && (
            <div className="d-flex align-items-center gap-3">
              <span>Welcome, {user.first_name}!</span>
              <div className="d-flex gap-2">
                <Link to="/dashboard" className="btn btn-secondary" style={{ fontSize: '0.9rem' }}>
                  Dashboard
                </Link>
                <Link to="/tasks" className="btn btn-secondary" style={{ fontSize: '0.9rem' }}>
                  Tasks
                </Link>
                <Link to="/profile" className="btn btn-secondary" style={{ fontSize: '0.9rem' }}>
                  Profile
                </Link>
                <button 
                  onClick={handleLogout} 
                  className="btn btn-danger" 
                  style={{ fontSize: '0.9rem' }}
                >
                  Logout
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </nav>
  );
};

export default Navbar;




