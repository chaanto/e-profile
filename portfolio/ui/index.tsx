import { Route, Routes } from 'react-router';
import { CardsList } from './pages/CardsList';
import { CertificatesList } from './pages/CertificatesList';
import { EventsList } from './pages/EventsList';
import { MessagesList } from './pages/MessagesList';
import { ProfilePage } from './pages/ProfilePage';
import { RoleProjectsList } from './pages/RoleProjectsList';
import { RolesList } from './pages/RolesList';
import { SkillGroupsList } from './pages/SkillGroupsList';

export default function PortfolioApp() {
  return (
    <Routes>
      <Route index element={<RolesList />} />
      <Route path="projects" element={<RoleProjectsList />} />
      <Route path="career" element={<EventsList />} />
      <Route path="cards" element={<CardsList />} />
      <Route path="skills" element={<SkillGroupsList />} />
      <Route path="certificates" element={<CertificatesList />} />
      <Route path="profile" element={<ProfilePage />} />
      <Route path="messages" element={<MessagesList />} />
    </Routes>
  );
}
