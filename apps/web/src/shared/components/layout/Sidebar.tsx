import {
  List,
  ListItem,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Toolbar,
  Typography,
  Divider,
} from '@mui/material';
import EmojiEventsIcon from '@mui/icons-material/EmojiEvents';
import SportsEsportsIcon from '@mui/icons-material/SportsEsports';
import LeaderboardIcon from '@mui/icons-material/Leaderboard';
import GroupsIcon from '@mui/icons-material/Groups';
import { useNavigate, useLocation } from 'react-router-dom';

interface SidebarProps {
  onNavigate?: () => void;
}

const navItems = [
  { label: 'Tournaments', icon: <EmojiEventsIcon />, path: '/tournaments' },
  { label: 'Games', icon: <SportsEsportsIcon />, path: '/games' },
  { label: 'Leaderboard', icon: <LeaderboardIcon />, path: '/leaderboard' },
  { label: 'Teams', icon: <GroupsIcon />, path: '/teams' },
];

export const Sidebar = ({ onNavigate }: SidebarProps) => {
  const navigate = useNavigate();
  const location = useLocation();

  const handleNav = (path: string) => {
    navigate(path);
    onNavigate?.();
  };

  return (
    <>
      <Toolbar>
        <Typography variant="h6" fontWeight={700} color="primary">
          ArenaForge
        </Typography>
      </Toolbar>
      <Divider />
      <List>
        {navItems.map(({ label, icon, path }) => (
          <ListItem key={path} disablePadding>
            <ListItemButton
              selected={location.pathname.startsWith(path)}
              onClick={() => handleNav(path)}
            >
              <ListItemIcon>{icon}</ListItemIcon>
              <ListItemText primary={label} />
            </ListItemButton>
          </ListItem>
        ))}
      </List>
    </>
  );
};
