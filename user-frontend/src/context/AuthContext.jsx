import { createContext, useContext, useState, useCallback } from 'react';

const AuthContext = createContext(null);

const storage = sessionStorage;

export function AuthProvider({ children }) {
  const [token, setToken] = useState(() => storage.getItem('token') || '');
  const [role, setRole] = useState(() => storage.getItem('role') || '');
  const [userId, setUserId] = useState(() => storage.getItem('user_id') || '');

  const login = useCallback((tokenVal, userIdVal, roleVal) => {
    storage.setItem('token', tokenVal);
    storage.setItem('user_id', String(userIdVal));
    storage.setItem('role', roleVal);
    setToken(tokenVal);
    setUserId(String(userIdVal));
    setRole(roleVal);
  }, []);

  const logout = useCallback(() => {
    storage.clear();
    setToken('');
    setUserId('');
    setRole('');
  }, []);

  const isLoggedIn = !!token;
  const isCandidate = role === 'candidate';

  return (
    <AuthContext.Provider value={{ token, role, userId, isLoggedIn, isCandidate, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within AuthProvider');
  return ctx;
}
