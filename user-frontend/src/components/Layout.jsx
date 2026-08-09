import { Outlet, useNavigate } from 'react-router-dom';
import { Layout as AntLayout, Button, Dropdown, Avatar, Badge } from 'antd';
import { UserOutlined, LogoutOutlined, FileTextOutlined, HomeOutlined, ProfileOutlined, RobotOutlined } from '@ant-design/icons';
import { useAuth } from '../context/AuthContext';

const { Header, Content, Footer } = AntLayout;

export default function AppLayout() {
  const { isLoggedIn, logout } = useAuth();
  const navigate = useNavigate();

  const userMenuItems = [
    { key: 'profile', icon: <ProfileOutlined />, label: '个人档案', onClick: () => navigate('/dashboard') },
    { key: 'ai', icon: <RobotOutlined />, label: 'AI 简历优化', onClick: () => { navigate('/dashboard'); setTimeout(() => document.querySelector('[data-node-key="ai"]')?.click(), 200); } },
    { type: 'divider' },
    { key: 'logout', icon: <LogoutOutlined />, label: '退出登录', onClick: () => { logout(); navigate('/login'); } },
  ];

  return (
    <AntLayout style={{ minHeight: '100vh' }}>
      <Header style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        background: '#fff', borderBottom: '1px solid #f0f0f0',
        padding: '0 40px', height: 56, position: 'sticky', top: 0, zIndex: 100,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 32 }}>
          <div onClick={() => navigate('/')} style={{ fontSize: 20, fontWeight: 700, color: '#1677ff', cursor: 'pointer', display: 'flex', alignItems: 'center', gap: 8 }}>
            <FileTextOutlined /> 聘GO
          </div>
          <Button type="text" icon={<HomeOutlined />} onClick={() => navigate('/')} style={{ fontSize: 14 }}>岗位广场</Button>
        </div>
        <div>
          {isLoggedIn ? (
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <Avatar icon={<UserOutlined />} style={{ background: '#1677ff', cursor: 'pointer' }} size="small" />
            </Dropdown>
          ) : (
            <div style={{ display: 'flex', gap: 8 }}>
              <Button onClick={() => navigate('/login')}>登录</Button>
              <Button type="primary" onClick={() => navigate('/register')}>注册</Button>
            </div>
          )}
        </div>
      </Header>
      <Content style={{ background: '#f5f5f5' }}>
        <Outlet />
      </Content>
      <Footer style={{ textAlign: 'center', color: '#999', background: '#fff', borderTop: '1px solid #f0f0f0' }}>
        聘GO — 智能招聘平台
      </Footer>
    </AntLayout>
  );
}
