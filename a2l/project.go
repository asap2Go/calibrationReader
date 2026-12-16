package a2l

import (
	"errors"

)

type Project struct {
	Name              string
	nameSet           bool
	longIdentifier    string
	longIdentifierSet bool
	header            header
	Modules           []Module
}

func parseProject(tok *tokenGenerator) (Project, error) {
	p := Project{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginHeaderToken:
			p.header, err = parseHeader(tok)
			if err != nil {
				log.Error("project header could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("project header successfully parsed")
		case beginModuleToken:
			var buf Module
			//decision whether to parse the module multithreaded or not
			if useMultithreading {
				buf, err = parseModuleMultithreaded(tok)
			} else {
				buf, err = parseModule(tok)
			}
			if err != nil {
				log.Error("project module could not be parsed", "err", err)
				break forLoop
			}
			p.Modules = append(p.Modules, buf)
			log.Debug("project module successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("project could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endProjectToken {
				if !p.longIdentifierSet {
					err = missing(endProjectToken, p.Name, required{"Name", p.nameSet}, required{"LongIdentifier", p.longIdentifierSet})
					log.Error("project could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("project could not be parsed", "err", err)
				break forLoop
			} else if !p.nameSet {
				p.Name = tok.current()
				p.nameSet = true
				log.Debug("project name successfully parsed")
			} else if !p.longIdentifierSet {
				p.longIdentifier = tok.current()
				p.longIdentifierSet = true
				log.Debug("project longIdentifier successfully parsed")
			}
		}
	}
	return p, err
}
