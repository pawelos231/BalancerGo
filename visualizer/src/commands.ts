// Code generated from simulator/http/contract/commands.go; DO NOT EDIT.
// Regenerate: cd simulator && go generate ./http/server

export enum CommandType {
  StartSimulation = "startSimulation",
  StopSimulation = "stopSimulation",
  SetAlgorithm = "setAlgorithm",
  SpawnClient = "spawnClient",
  SetInspection = "setInspection",
}
