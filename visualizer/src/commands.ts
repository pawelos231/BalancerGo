// Code generated from simulator/http/commands.go; DO NOT EDIT.
// Regenerate: cd simulator && go generate ./http

export enum CommandType {
  StartSimulation = "startSimulation",
  StopSimulation = "stopSimulation",
  SetAlgorithm = "setAlgorithm",
  SpawnClient = "spawnClient",
  SetInspection = "setInspection",
}
