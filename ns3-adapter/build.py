"""Build and test the pinned comparison profile against an existing ns-3 prefix."""
from pathlib import Path
import argparse
import hashlib
import json
import re
import subprocess

PIN = '3e18906af20532e2e0433c3522b3d7977aee9d2d'
HERE = Path(__file__).resolve().parent
LIBRARIES = ('point-to-point', 'internet', 'traffic-control', 'network', 'stats', 'core')


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--ns3-prefix', type=Path, required=True)
    parser.add_argument('--ns3-source', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    prefix = args.ns3_prefix.resolve()
    source = args.ns3_source.resolve()
    output = args.output.resolve()
    revision = subprocess.check_output(['git', '-C', str(source), 'rev-parse', 'HEAD'],
                                       text=True).strip()
    if revision != PIN:
        parser.error('ns-3 source revision differs from the supported pin')
    changes = subprocess.check_output(['git', '-C', str(source), 'status', '--porcelain',
                                       '--untracked-files=no', '--', 'src'], text=True)
    if changes.strip():
        parser.error('ns-3 core source has local changes')
    # Check installed interfaces too; a bare prefix does not carry its Git revision.
    headers = ('tcp-socket-base.h', 'tcp-congestion-ops.h', 'tcp-cubic.h')
    for header in headers:
        installed = prefix / 'include/ns3' / header
        # ns-3's build tree can export a one-line include instead of a copy.
        include = re.fullmatch(r'\s*#include "([^"]+)"\s*', installed.read_text())
        if include:
            installed = (installed.parent / include.group(1)).resolve()
        if (source / 'src/internet/model' / header).read_text() != installed.read_text():
            parser.error('installed header differs from the pinned source: ' + header)
    libraries = {name: prefix / 'lib' / ('libns3-dev-' + name + '.so')
                 for name in LIBRARIES}
    for library in libraries.values():
        if not library.is_file():
            parser.error('required ns-3 library missing: ' + str(library))
    output.mkdir(parents=True, exist_ok=True)
    compiler = ['g++', '-std=c++23', '-O3', '-DNDEBUG',
                '-I' + str(prefix / 'include'), '-I' + str(HERE)]
    linker = ['-L' + str(prefix / 'lib'), '-Wl,-rpath,' + str(prefix / 'lib')]
    linker += ['-lns3-dev-' + library for library in LIBRARIES]
    commands = []
    for entrypoint in ('reference-cubic-tests', 'reference-socket-tests', 'ns3-reference'):
        binary = output / entrypoint
        command = compiler + [str(HERE / (entrypoint + '.cc')),
                              str(HERE / 'reference-cubic.cc')] + linker + ['-o', str(binary)]
        subprocess.run(command, check=True)
        commands.append(command)
        if entrypoint.endswith('-tests'):
            subprocess.run([str(binary)], check=True)

    subprocess.run(['python3', str(HERE / 'check-runs.py'), str(output / 'ns3-reference')], check=True)
    metadata = {
        'profiles': ['stock', 'lb-reference-v1', 'lb-reference-sack-v2'],
        'expectedUpstreamCommit': PIN,
        'verifiedSourceRevision': revision,
        'installedHeadersMatchPinnedSource': True,
        'libraryBuildProvenance': 'Existing prefix; source revision and headers checked. '
                                  'Binary libraries are hashed, not rebuilt by this tool.',
        'defaultProfile': 'lb-reference-v1',
        'compiler': subprocess.check_output(['g++', '--version'], text=True).splitlines()[0],
        'commands': commands,
        'sources': {file.name: sha(file) for file in sorted(HERE.iterdir())
                    if file.is_file() and file.suffix in ('.cc', '.h', '.py', '.md')},
        'libraries': {file.name: sha(file.resolve()) for file in libraries.values()},
        'binarySHA256': sha(output / 'ns3-reference'),
    }
    (output / 'profile.json').write_text(json.dumps(metadata, indent=2) + '\n')
    print(json.dumps({'binary': str(output / 'ns3-reference'),
                      'profile': str(output / 'profile.json')}))


if __name__ == '__main__':
    main()
