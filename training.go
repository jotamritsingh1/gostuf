// MLPTrain train a mlp MultiLayerNetwork with BackPropagation algorithm for as
          output := make([]float64, len(mapped))
  func MLPTrain(mlp *MultiLayerNetwork, patterns []Pattern, mapped []string, epoc
            epoch := 0
          output := make([]float64, len(mapped))
          // for fixed number of epochs
          for {
                  // for each pattern in training set
                  for _, pattern := range patterns {
                  // setup desired output for each unit
                          for io, _ := range output {
                          output[io] = 0.0
                          }
                          // setup desired output for specific class of pattern f
                          output[int(pattern.SingleExpectation)] = 1.0
                          // back propagation
                          BackPropagate(mlp, &pattern, output)
                          }
                          log.WithFields(log.Fields{
                          "level": "info"
                           "place": "validation",
                          "method": "MLPTrain",
                          "epoch": epoch,
                          }).Debug("Training epoch completed.")
            
                          // if max number of epochs is reached
                          if epoch > epochs {
                          // exit
                          break
                          }
                          // increase number of epoch
                          epoch++
                  }
  }
                
