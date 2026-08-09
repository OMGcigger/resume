import { Navigate } from 'react-router-dom';
import { Tabs, Typography } from 'antd';
import { useAuth } from '../context/AuthContext';
import Profile from '../components/Profile';
import MyResumes from '../components/MyResumes';
import MyApplications from '../components/MyApplications';
import AIChat from '../components/AIChat';

const { Title } = Typography;

export default function Dashboard() {
  const { isLoggedIn } = useAuth();

  if (!isLoggedIn) return <Navigate to="/login" replace />;

  return (
    <div style={{ maxWidth: 900, margin: '0 auto', padding: '24px 16px' }}>
      <Title level={3} style={{ marginBottom: 24 }}>个人中心</Title>
      <Tabs
        tabBarStyle={{ background: '#fff', padding: '0 16px', borderRadius: 8, marginBottom: 16 }}
        items={[
          { key: 'profile', label: '个人档案', children: <Profile /> },
          { key: 'resumes', label: '我的简历', children: <MyResumes /> },
          { key: 'applications', label: '我的投递', children: <MyApplications /> },
          { key: 'ai', label: 'AI 简历优化', children: <AIChat /> },
        ]}
      />
    </div>
  );
}
