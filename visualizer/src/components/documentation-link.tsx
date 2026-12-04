import { Button } from '@mui/material';
import MenuBookOutlinedIcon from '@mui/icons-material/MenuBookOutlined';
import { Link as RouterLink, useLocation } from 'react-router';

// Open the documentation section for this entry point.
export default function DocumentationLink({ to = '/docs' }: { to?: string }) {
  const pathname = useLocation().pathname;
  const active = pathname === to || pathname.startsWith(`${to}/`);

  return (
    <Button
      component={RouterLink} to={to} size="small"
      startIcon={<MenuBookOutlinedIcon />}
      aria-current={active ? 'page' : undefined}
      sx={{
        textTransform: 'none', whiteSpace: 'nowrap',
        bgcolor: active ? 'action.selected' : undefined,
      }}
    >
      View Docs
    </Button>
  );
}
