import {
  Box, Button, Dialog, DialogActions, DialogContent, DialogContentText, DialogTitle, Typography,
} from '@mui/material';
import type { CapacityWeightConfirmation } from '../scenarios/apply';
import { formatVirtualSeconds } from '../scenarios/planned-topology';

interface CapacityWeightDialogProps {
  confirmation: CapacityWeightConfirmation | null;
}

function CapacityWeightDialog({ confirmation }: CapacityWeightDialogProps) {
  return (
    <Dialog
      open={confirmation !== null}
      onClose={() => confirmation?.respond(false)}
      aria-labelledby="capacity-weight-title"
      aria-describedby="capacity-weight-description"
      maxWidth="sm"
      fullWidth
      sx={{ zIndex: theme => theme.zIndex.modal + 1 }}
    >
      <DialogTitle id="capacity-weight-title">Apply automatic base weights?</DialogTitle>
      <DialogContent>
        <DialogContentText id="capacity-weight-description">
          Auto ignores the backend weights you entered and calculates base weights from configured resources.
        </DialogContentText>
        <Box component="ul" sx={{ mt: 2, mb: 0, pl: 3, maxHeight: 240, overflow: 'auto' }}>
          {confirmation?.warnings.map(warning => (
            <Typography component="li" variant="body2" key={warning.path} sx={{ mb: 1, overflowWrap: 'anywhere' }}>
              Backend {warning.backendId}: state {formatVirtualSeconds(warning.stateAtNanoseconds)} s,
              {' '}declared weight {warning.declaredWeight}.
            </Typography>
          ))}
        </Box>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={() => confirmation?.respond(false)} autoFocus>Back to editing</Button>
        <Button onClick={() => confirmation?.respond(true)} variant="contained">Apply automatic base weights</Button>
      </DialogActions>
    </Dialog>
  );
}

export default CapacityWeightDialog;
