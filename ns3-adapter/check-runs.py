"""Black-box checks of the pinned ns-3 executable, independent of measured campaigns."""
from pathlib import Path
import json
import subprocess
import sys
import tempfile

exe = Path(sys.argv[1]).resolve()

def run(*opts):
    return json.loads(subprocess.check_output([exe, *opts], timeout=30))


with tempfile.TemporaryDirectory() as temp:
    root = Path(temp)
    clients = root / 'flows'
    clients.write_text('1000000000 32768\n' * 4)
    rates = root / 'rates'
    rates.write_text('1005000000 50000000\n1010000000 100000000\n')
    for stock in ('true', 'false'):
        common = ['--stock=' + stock, '--sack=true', '--initialWindow=16',
                  '--ssthresh=64240', '--receiveWindow=64240', '--bitrate=10Mbps']
        for algorithm in (['newReno', 'cubic'] if stock == 'true' else ['newReno', 'cubic', 'reno']):
            out = run(*common, '--algorithm=' + algorithm, '--bytes=262144',
                      '--dropTargets=4381,7301,11681')
            assert out['complete'] and out['synSack'] and out['synAckSack']
            assert out['physicalReceiveDropCount'] == 3 and out['sackBlocks'] >= 3
            assert out['classicPartialAckExits'] == 0
            assert out['clientAcknowledgedPayloadBytes'] == out['serverReceivedBytes'] == 262144
            if stock == 'false':
                assert out['sackPartialAcksInRecovery'] > 0
        for capacity in (3, 1024):
            out = run(*common, '--initialWindow=3', '--clientBitrate=1Gbps',
                      '--delayMs=0.1', '--flowsFile=' + str(clients),
                      '--queuePackets=' + str(capacity), '--rateChangesFile=' + str(rates))
            assert len(out['flows']) == 4
            assert out['rateChanges'] == [[1005000000, 50000000], [1010000000, 100000000]]
            assert sum(f['drops'] for f in out['flows']) == out['nativeQueueDropPackets']
            assert (out['nativeQueueDropPackets'] > 0) == (capacity == 3)
            for i, f in enumerate(out['flows']):
                assert f['id'] == i and f['start'] == 10**9 and f['final'] > f['start']
                assert f['received'] == f['confirmed'] == 32768
                assert f['tx'] == f['serverRx'] + f['clientRx'] + f['drops']
                assert f['synSack'] and f['synAckSack']
                assert (f['sackBlocks'] > 0) == (capacity == 3)
        legacy = run('--stock=' + stock, '--algorithm=cubic', '--bytes=262144',
                     '--bitrate=10Mbps', '--initialWindow=16', '--dropTargets=4381,7301,11681')
        assert not legacy['synSack'] and not legacy['synAckSack'] and not legacy['sackBlocks']
        assert legacy['complete'] and legacy['physicalReceiveDropCount'] == 3
        assert (legacy['classicPartialAckExits'] > 0) == (stock == 'false')
print('Single uploads, SACK recovery, network sharing, rate changes and overflow passed.')
