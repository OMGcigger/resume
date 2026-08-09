import { useState } from 'react';
import { Routes, Route, useNavigate, useLocation } from 'react-router-dom';
import { Layout, Menu, Button, theme } from 'antd';
import {
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  FileTextOutlined,
  RobotOutlined,
  LogoutOutlined,
} from '@ant-design/icons';
import { useAuth } from '../context/AuthContext';
import PositionList from './PositionList';
import PositionForm from './PositionForm';
import Candidates from './Candidates';
import AIChat from './AIChat';

const { Header, Sider, Content } = Layout;

export default function Dashboard() {
  const [collapsed, setCollapsed] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { token: colorBgContainer } = theme.useToken();
  const { logout } = useAuth();

  const getSelectedKey = () => {
    if (location.pathname.startsWith('/ai')) return 'ai';
    return 'positions';
  };

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  const menuItems = [
    { key: 'positions', icon: <FileTextOutlined />, label: '岗位管理' },
    { key: 'ai', icon: <RobotOutlined />, label: 'AI 助手' },
  ];

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider trigger={null} collapsible collapsed={collapsed}>
        <div style={{ height: 48, margin: 16, color: '#fff', textAlign: 'center', fontSize: collapsed ? 14 : 18, fontWeight: 'bold' }}>
          {collapsed ? 'HR' : 'HR 管理端'}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[getSelectedKey()]}
          items={menuItems}
          onClick={({ key }) => navigate(key === 'positions' ? '/' : `/${key}`)}
        />
      </Sider>
      <Layout>
        <Header style={{ padding: '0 16px', background: colorBgContainer, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <Button
            type="text"
            icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
            onClick={() => setCollapsed(!collapsed)}
          />
          <Button type="text" icon={<LogoutOutlined />} onClick={handleLogout}>
            退出
          </Button>
        </Header>
        <Content style={{ margin: 24, padding: 24, background: colorBgContainer, borderRadius: 8, overflow: 'auto' }}>
          <Routes>
            <Route path="/" element={<PositionList />} />
            <Route path="/positions/new" element={<PositionForm />} />
            <Route path="/positions/:id/edit" element={<PositionForm />} />
            <Route path="/positions/:id/candidates" element={<Candidates />} />
            <Route path="/ai" element={<AIChat />} />
          </Routes>
        </Content>
      </Layout>
    </Layout>
  );
}
